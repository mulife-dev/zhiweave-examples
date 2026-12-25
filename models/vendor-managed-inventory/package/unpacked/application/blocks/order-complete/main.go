package block

import (
	"context"
	"fmt"

	"github.com/muidea/magicBase/internal/modules/blocks/interpreter/pkg/helper"
)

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

	lines, _, err := helper.FilterEntityValue(ctx, map[string]any{
		"_entityName":    "replenishmentLine",
		"_entityPkgPath": "/inventory",
		"pagination":     map[string]any{"pageSize": 100, "pageNum": 1},
	})
	if err != nil {
		return err
	}

	orderIDs := []string{}
	deltaByInv := map[string]int64{}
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
	}

	mutations := make([]map[string]any, 0, len(orderIDs))
	for _, invID := range orderIDs {
		invRow := map[string]any{}
		if err := helper.QueryEntityValue(ctx, map[string]any{
			"_entityName":    "storeInventory",
			"_entityPkgPath": "/inventory",
			"id":             invID,
		}, invRow); err != nil {
			return err
		}
		mutations = append(mutations, map[string]any{
			"entity":          "/inventory/storeInventory",
			"operation":       "adjust",
			"id":              invID,
			"expectedVersion": fmt.Sprint(invRow["version"]),
			"adjustments": []map[string]any{
				{
					"field": "stockCount",
					"delta": deltaByInv[invID],
					"min":   0,
					"max":   1000000,
				},
			},
		})
	}
	output["mutations"] = mutations
	return nil
}
