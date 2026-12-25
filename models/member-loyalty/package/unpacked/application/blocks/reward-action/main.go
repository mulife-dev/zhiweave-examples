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
	record, ok := input["record"].(map[string]any)
	if !ok {
		return fmt.Errorf("缺少奖励发放单记录")
	}
	memberID, pts, status, err := validateRewardAction(action, record)
	if err != nil {
		return err
	}
	if action == "void" && status != "issued" {
		output["mutations"] = []map[string]any{}
		return nil
	}

	memberRow := map[string]any{}
	if err := helper.QueryEntityValue(ctx, map[string]any{
		"_entityName":    "member",
		"_entityPkgPath": "/memberLoyalty",
		"id":             memberID,
	}, memberRow); err != nil {
		return err
	}
	ver := fmt.Sprint(memberRow["version"])
	delta := pts
	if action == "void" {
		delta = -pts
	}
	output["mutations"] = []map[string]any{
		{
			"entity":          "/memberLoyalty/member",
			"operation":       "adjust",
			"id":              fmt.Sprint(memberID),
			"expectedVersion": ver,
			"adjustments": []map[string]any{
				{
					"field": "pointsBalance",
					"delta": delta,
					"min":   0,
					"max":   10000000,
				},
			},
		},
	}
	return nil
}
