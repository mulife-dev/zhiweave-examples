package block

import (
	"context"
	"fmt"
	"math"
	"strings"

	"github.com/muidea/magicBase/internal/modules/blocks/interpreter/pkg/helper"
)

func Handle(ctx context.Context, input map[string]any, output map[string]any) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	action, _ := input["action"].(string)
	if action != "adjust-points" {
		output["mutations"] = []map[string]any{}
		return nil
	}
	record, ok := input["record"].(map[string]any)
	if !ok {
		return fmt.Errorf("缺少会员记录")
	}
	memberID, delta, reason, externalOrderNo, occurredAt, err := parseAdjustPointsInput(record, input["input"])
	if err != nil {
		return err
	}
	if occurredAt == "" {
		if s, ok := record["updatedAt"].(string); ok && strings.TrimSpace(s) != "" {
			occurredAt = strings.TrimSpace(s)
		} else if s, ok := record["createdAt"].(string); ok && strings.TrimSpace(s) != "" {
			occurredAt = strings.TrimSpace(s)
		}
	}
	if occurredAt == "" {
		return fmt.Errorf("缺少有效的入账时间 occurredAt")
	}

	memberRow := map[string]any{}
	if err := helper.QueryEntityValue(ctx, map[string]any{
		"_entityName":    "member",
		"_entityPkgPath": "/memberLoyalty",
		"id":             memberID,
	}, memberRow); err != nil {
		return err
	}
	curBal := parseFloat(memberRow["pointsBalance"])
	nextBal := math.Round((curBal+delta)*100) / 100
	if nextBal < 0 || nextBal > 10000000 {
		return fmt.Errorf("调整后积分结余超出允许范围 [0, 10000000]: %.2f", nextBal)
	}
	ver := fmt.Sprint(memberRow["version"])
	ledgerFields := map[string]any{
		"memberId":     map[string]any{"id": memberID},
		"deltaPoints":  delta,
		"balanceAfter": nextBal,
		"reason":       reason,
		"occurredAt":   occurredAt,
	}
	if externalOrderNo != "" {
		ledgerFields["externalOrderNo"] = externalOrderNo
	}
	output["mutations"] = []map[string]any{
		{
			"entity":          "/memberLoyalty/member",
			"operation":       "adjust",
			"id":              memberID,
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
		{
			"entity":    "/memberLoyalty/creditLedger",
			"operation": "insert",
			"fields":    ledgerFields,
		},
	}
	output["result"] = map[string]any{
		"memberNo":     fmt.Sprint(memberRow["memberNo"]),
		"deltaPoints":  delta,
		"balanceAfter": nextBal,
	}
	return nil
}
