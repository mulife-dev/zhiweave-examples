package block

import (
	"context"
	"fmt"
	"math"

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
	policyMin := parseFloatOrDefault(policyRow["minOrderAmount"], 100.0)
	policyRate := parseFloatOrDefault(policyRow["rate"], 10.0)
	if policyRate <= 0 {
		return fmt.Errorf("激励策略倍率无效")
	}
	if amount < policyMin {
		output["items"] = []any{}
		return nil
	}
	tier := "standard"
	multiplier := (policyRate / 100.0) * 0.5
	if amount >= 1000.0 {
		tier = "bonus"
		multiplier = policyRate / 100.0
	}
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
