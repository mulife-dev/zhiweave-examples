package block

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/muidea/magicBase/internal/modules/blocks/interpreter/pkg/helper"
)

func toFloat64(raw any) float64 {
	if raw == nil {
		return 0
	}
	v, err := strconv.ParseFloat(strings.TrimSpace(fmt.Sprint(raw)), 64)
	if err != nil {
		return 0
	}
	return v
}

func toInt64Zero(raw any) int64 {
	if raw == nil {
		return 0
	}
	n, err := strconv.ParseInt(strings.TrimSpace(fmt.Sprint(raw)), 10, 64)
	if err != nil {
		f, fErr := strconv.ParseFloat(strings.TrimSpace(fmt.Sprint(raw)), 64)
		if fErr != nil {
			return 0
		}
		return int64(f)
	}
	return n
}

func extractFirstRefID(val any) string {
	switch v := val.(type) {
	case []any:
		for _, item := range v {
			if id := extractRefID(item); id != "" {
				return id
			}
		}
		return ""
	default:
		return extractRefID(val)
	}
}

func Handle(ctx context.Context, input map[string]any, output map[string]any) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	action, _ := input["action"].(string)
	if action != "complete" {
		output["mutations"] = []map[string]any{}
		return nil
	}
	record, ok := input["record"].(map[string]any)
	if !ok {
		return fmt.Errorf("缺少补货单记录")
	}
	orderID := extractRefID(record["id"])
	if orderID == "" {
		return fmt.Errorf("补货单缺少主键标识")
	}
	orderNo := strings.TrimSpace(fmt.Sprint(record["orderNo"]))
	if orderNo == "" || orderNo == "<nil>" {
		orderNo = orderID
	}

	actInput, _ := input["input"].(map[string]any)
	occurredAt := ""
	if actInput != nil {
		if s, ok := actInput["occurredAt"].(string); ok {
			occurredAt = strings.TrimSpace(s)
		}
	}
	if occurredAt == "" {
		if s, ok := record["updatedAt"].(string); ok && strings.TrimSpace(s) != "" {
			occurredAt = strings.TrimSpace(s)
		} else if s, ok := record["createdAt"].(string); ok && strings.TrimSpace(s) != "" {
			occurredAt = strings.TrimSpace(s)
		}
	}

	orderIDs := []string{}
	deltaByInv := map[string]int64{}
	priceByInv := map[string]float64{}
	for pageNum := 1; pageNum <= 5; pageNum++ {
		lines, _, err := helper.FilterEntityValue(ctx, map[string]any{
			"_entityName":    "replenishmentLine",
			"_entityPkgPath": "/inventory",
			"params":         map[string]any{"orderId": orderID},
			"pagination":     map[string]any{"pageSize": 100, "pageNum": pageNum},
		})
		if err != nil {
			return err
		}
		for _, line := range lines {
			if extractRefID(line["orderId"]) != orderID {
				continue
			}
			invID := extractRefID(line["inventoryId"])
			qty, ok := toPositiveInt64(line["quantity"])
			if invID == "" || !ok {
				continue
			}
			if _, exists := deltaByInv[invID]; !exists {
				orderIDs = append(orderIDs, invID)
			}
			deltaByInv[invID] += qty
			if p := toFloat64(line["unitPrice"]); p > 0 {
				priceByInv[invID] = p
			}
		}
		if len(lines) < 100 {
			break
		}
	}

	mutations := make([]map[string]any, 0, len(orderIDs)*3)
	shelfOrder := []string{}
	shelfDelta := map[string]int64{}
	for _, invID := range orderIDs {
		invRow := map[string]any{}
		if err := helper.QueryEntityValue(ctx, map[string]any{
			"_entityName":    "storeInventory",
			"_entityPkgPath": "/inventory",
			"id":             invID,
		}, invRow); err != nil {
			return err
		}
		curVer := toInt64Zero(invRow["version"])
		curStock := toInt64Zero(invRow["stockCount"])
		safetyStock := toInt64Zero(invRow["safetyStock"])
		delta := deltaByInv[invID]
		mutations = append(mutations, map[string]any{
			"entity":          "/inventory/storeInventory",
			"operation":       "adjust",
			"id":              invID,
			"expectedVersion": fmt.Sprint(curVer),
			"adjustments": []map[string]any{
				{
					"field": "stockCount",
					"delta": delta,
					"min":   0,
					"max":   1000000,
				},
			},
		})
		invStatus, _ := invRow["status"].(string)
		if (invStatus == "low_stock" || invStatus == "out_of_stock") && curStock+delta > safetyStock {
			mutations = append(mutations, map[string]any{
				"entity":          "/inventory/storeInventory",
				"operation":       "action",
				"action":          "restock",
				"id":              invID,
				"expectedVersion": fmt.Sprint(curVer + 1),
			})
		}

		storeID := extractRefID(invRow["storeId"])
		specID := extractRefID(invRow["productSpecId"])
		unitPrice := priceByInv[invID]
		if unitPrice <= 0 {
			unitPrice = toFloat64(invRow["unitPrice"])
		}
		if storeID != "" && specID != "" && unitPrice > 0 && occurredAt != "" {
			mutations = append(mutations, map[string]any{
				"entity":    "/inventory/stockMovement",
				"operation": "insert",
				"fields": map[string]any{
					"lineNo":        fmt.Sprintf("RCV-%s-%s", orderNo, invID),
					"direction":     "in",
					"storeId":       map[string]any{"id": storeID},
					"inventoryId":   map[string]any{"id": invID},
					"productSpecId": map[string]any{"id": specID},
					"quantity":      delta,
					"unitPrice":     unitPrice,
					"occurredAt":    occurredAt,
				},
			})
		}

		if shelfID := extractFirstRefID(invRow["shelfIds"]); shelfID != "" {
			if _, exists := shelfDelta[shelfID]; !exists {
				shelfOrder = append(shelfOrder, shelfID)
			}
			shelfDelta[shelfID] += delta
		}
	}

	for _, shelfID := range shelfOrder {
		shelfRow := map[string]any{}
		if err := helper.QueryEntityValue(ctx, map[string]any{
			"_entityName":    "shelf",
			"_entityPkgPath": "/inventory",
			"id":             shelfID,
		}, shelfRow); err != nil {
			return err
		}
		shelfStatus, _ := shelfRow["status"].(string)
		if shelfStatus != "active" {
			continue
		}
		capVal := toInt64Zero(shelfRow["capacity"])
		usedVal := toInt64Zero(shelfRow["usedCapacity"])
		remain := capVal - usedVal
		if remain <= 0 {
			continue
		}
		inc := shelfDelta[shelfID]
		if inc > remain {
			inc = remain
		}
		if inc > 0 {
			mutations = append(mutations, map[string]any{
				"entity":          "/inventory/shelf",
				"operation":       "adjust",
				"id":              shelfID,
				"expectedVersion": fmt.Sprint(toInt64Zero(shelfRow["version"])),
				"adjustments": []map[string]any{
					{
						"field": "usedCapacity",
						"delta": inc,
						"min":   0,
						"max":   capVal,
					},
				},
			})
		}
	}

	output["mutations"] = mutations
	return nil
}
