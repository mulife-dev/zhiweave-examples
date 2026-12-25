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
	rows, _, err := helper.FilterEntityValue(ctx, map[string]any{
		"_entityName":    "storeInventory",
		"_entityPkgPath": "/inventory",
		"_pageNum":       1,
		"_pageSize":      100,
	})
	if err != nil {
		return err
	}
	lowCount, oosCount := countInventoryAlerts(rows)
	output["mutations"] = []map[string]any{}
	output["result"] = map[string]any{
		"lowStockCount":   lowCount,
		"outOfStockCount": oosCount,
		"summary":         fmt.Sprintf("全网巡检：低库存 %d 项，缺货 %d 项", lowCount, oosCount),
	}
	return nil
}
