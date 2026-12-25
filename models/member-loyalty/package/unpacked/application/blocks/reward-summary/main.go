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
		"_entityName":    "creditReward",
		"_entityPkgPath": "/memberLoyalty",
		"_pageNum":       1,
		"_pageSize":      100,
	})
	if err != nil {
		return err
	}
	pending := countPendingRewards(rows)
	output["mutations"] = []map[string]any{}
	output["result"] = map[string]any{
		"pendingCount": pending,
		"summary":      fmt.Sprintf("当前共有 %d 条待发放积分奖励", pending),
	}
	return nil
}
