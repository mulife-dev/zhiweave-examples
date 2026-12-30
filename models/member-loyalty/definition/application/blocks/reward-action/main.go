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
	ver := fmt.Sprint(memberRow["version"])
	curBal := parseFloatOrZero(memberRow["pointsBalance"])
	delta := pts
	rewardCode := strings.TrimSpace(fmt.Sprint(record["rewardCode"]))
	if rewardCode == "" || rewardCode == "<nil>" {
		rewardCode = strings.TrimSpace(fmt.Sprint(record["id"]))
	}
	reason := fmt.Sprintf("订单奖励发放 %s", rewardCode)
	if action == "void" {
		delta = -pts
		reason = fmt.Sprintf("订单奖励作废冲正 %s", rewardCode)
	}
	nextBal := math.Round((curBal+delta)*100) / 100
	if nextBal < 0 || nextBal > 10000000 {
		return fmt.Errorf("会员积分余额变更后超出允许范围 [0, 10000000]: %.2f", nextBal)
	}

	ledgerFields := map[string]any{
		"memberId":     map[string]any{"id": fmt.Sprint(memberID)},
		"deltaPoints":  delta,
		"balanceAfter": nextBal,
		"reason":       reason,
		"occurredAt":   occurredAt,
	}
	if extOrder, ok := record["externalOrderNo"].(string); ok && strings.TrimSpace(extOrder) != "" {
		ledgerFields["externalOrderNo"] = strings.TrimSpace(extOrder)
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
		{
			"entity":    "/memberLoyalty/creditLedger",
			"operation": "insert",
			"fields":    ledgerFields,
		},
	}
	return nil
}
