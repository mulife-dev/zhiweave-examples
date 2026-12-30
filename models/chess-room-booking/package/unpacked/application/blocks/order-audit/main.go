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
			"_entityName":    "bookingOrder",
			"_entityPkgPath": "/chessRoomBooking",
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
	pending := countPendingOrders(allRows)
	output["mutations"] = []map[string]any{}
	output["result"] = map[string]any{
		"pendingCount": pending,
		"summary":      fmt.Sprintf("当前共有 %d 笔待确认预订订单", pending),
	}
	return nil
}
