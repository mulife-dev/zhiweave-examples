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
	allRows := make([]map[string]any, 0, 100)
	for pageNum := 1; pageNum <= 5; pageNum++ {
		rows, _, err := helper.FilterEntityValue(ctx, map[string]any{
			"_entityName":    "storeInventory",
			"_entityPkgPath": "/inventory",
			"pagination":     map[string]any{"pageSize": 100, "pageNum": pageNum},
		})
		if err != nil {
			return err
		}
		allRows = append(allRows, rows...)
		if len(rows) < 100 {
			break
		}
	}
	lowCount, oosCount := countInventoryAlerts(allRows)
	output["mutations"] = []map[string]any{}
	output["result"] = map[string]any{
		"lowStockCount":   lowCount,
		"outOfStockCount": oosCount,
		"summary":         fmt.Sprintf("全网巡检：低库存 %d 项，缺货 %d 项", lowCount, oosCount),
	}
	return nil
}
