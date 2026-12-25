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
		"_entityName":    "bookingOrder",
		"_entityPkgPath": "/chessRoomBooking",
		"_pageNum":       1,
		"_pageSize":      100,
	})
	if err != nil {
		return err
	}
	pending := countPendingOrders(rows)
	output["mutations"] = []map[string]any{}
	output["result"] = map[string]any{
		"pendingCount": pending,
		"summary":      fmt.Sprintf("当前共有 %d 笔待确认预订订单", pending),
	}
	return nil
}
