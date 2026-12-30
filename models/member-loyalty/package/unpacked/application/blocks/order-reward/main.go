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
	record, ok := input["record"].(map[string]any)
	if !ok {
		return fmt.Errorf("缺少消费订单回传记录")
	}
	_, storeCode, orderNo, amount, err := validateOrderSync(record)
	if err != nil {
		return err
	}
	policyID, ok := extractRefID(record["policyId"])
	if !ok {
		return fmt.Errorf("缺少适用激励策略引用")
	}
	policyRow := map[string]any{}
	if err := helper.QueryEntityValue(ctx, map[string]any{
		"_entityName":    "rewardPolicy",
		"_entityPkgPath": "/memberLoyalty",
		"id":             policyID,
	}, policyRow); err != nil {
		return err
	}
	policyStatus, _ := policyRow["status"].(string)
	if strings.TrimSpace(policyStatus) != "active" {
		return fmt.Errorf("激励策略未启用: %s", policyStatus)
	}
	policyMin := parseFloatOrDefault(policyRow["minOrderAmount"], 0.0)
	policyRate := parseFloatOrDefault(policyRow["rate"], 0.0)
	if policyRate <= 0 {
		return fmt.Errorf("激励策略倍率无效")
	}
	bonusThreshold := parseFloatOrDefault(policyRow["bonusThreshold"], 0.0)
	if amount < policyMin {
		output["items"] = []any{}
		return nil
	}
	tier := "standard"
	if bonusThreshold > 0 && amount >= bonusThreshold {
		tier = "bonus"
	}
	multiplier := policyRate / 100.0
	points := math.Round(amount*multiplier*100) / 100
	if points < 1.0 {
		points = 1.0
	}
	output["items"] = []any{map[string]any{
		"rewardTier":   tier,
		"rewardPoints": points,
		"message":      fmt.Sprintf("门店 %s 订单 %s 消费 %.2f 达成 %s 奖励 %.2f 积分", storeCode, orderNo, amount, tier, points),
	}}
	return nil
}
