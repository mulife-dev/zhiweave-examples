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
	record, _ := input["record"].(map[string]any)
	invID, safetyDays, err := parseReplenishCheckInput(record, input["input"])
	if err != nil {
		return err
	}
	invRow := map[string]any{}
	if err := helper.QueryEntityValue(ctx, map[string]any{
		"_entityName":    "storeInventory",
		"_entityPkgPath": "/inventory",
		"id":             invID,
	}, invRow); err != nil {
		return err
	}
	currentQty := toInt64Val(invRow["stockCount"])
	safetyStock := toInt64Val(invRow["safetyStock"])
	targetQty := safetyStock + safetyDays*2
	gap := targetQty - currentQty
	if gap < 0 {
		gap = 0
	}
	output["mutations"] = []map[string]any{}
	output["result"] = map[string]any{
		"skuCode":           fmt.Sprint(invRow["skuCode"]),
		"currentQty":        currentQty,
		"safetyDays":        safetyDays,
		"suggestedOrderQty": gap,
	}
	return nil
}
