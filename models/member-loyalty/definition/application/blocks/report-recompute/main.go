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
	if action != "recompute" {
		output["mutations"] = []map[string]any{}
		return nil
	}
	record, ok := input["record"].(map[string]any)
	if !ok {
		return fmt.Errorf("缺少积分月结单记录")
	}
	reportID, memberID, periodKey, ver, err := validateReportRecord(record)
	if err != nil {
		return err
	}

	totalEarned := 0.0
	totalSpent := 0.0
	matched := 0
	for pageNum := 1; pageNum <= 5; pageNum++ {
		entries, _, err := helper.FilterEntityValue(ctx, map[string]any{
			"_entityName":    "creditLedger",
			"_entityPkgPath": "/memberLoyalty",
			"params":         map[string]any{"memberId": memberID},
			"pagination":     map[string]any{"pageSize": 100, "pageNum": pageNum},
		})
		if err != nil {
			return err
		}
		for _, row := range entries {
			if extractRefID(row["memberId"]) != memberID {
				continue
			}
			occ := strings.TrimSpace(fmt.Sprint(row["occurredAt"]))
			if periodKey != "" && !strings.HasPrefix(occ, periodKey) {
				continue
			}
			delta := parseFloat(row["deltaPoints"])
			if delta > 0 {
				totalEarned += delta
			} else if delta < 0 {
				totalSpent += -delta
			}
			matched++
		}
		if len(entries) < 100 {
			break
		}
	}

	totalEarned = math.Round(totalEarned*100) / 100
	totalSpent = math.Round(totalSpent*100) / 100
	if totalSpent > totalEarned {
		return fmt.Errorf("账期 %s 累计核销 %.2f 超过累计获赠 %.2f，无法更新月结单", periodKey, totalSpent, totalEarned)
	}

	output["mutations"] = []map[string]any{
		{
			"entity":          "/memberLoyalty/creditReport",
			"operation":       "update",
			"id":              reportID,
			"expectedVersion": ver,
			"fields": map[string]any{
				"totalEarned": totalEarned,
				"totalSpent":  totalSpent,
			},
		},
	}
	output["result"] = map[string]any{
		"reportCode":     fmt.Sprint(record["reportCode"]),
		"periodKey":      periodKey,
		"totalEarned":    totalEarned,
		"totalSpent":     totalSpent,
		"matchedEntries": matched,
	}
	return nil
}
