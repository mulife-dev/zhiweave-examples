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
	severity := parseSweepSeverity(input["input"])
	openCount, ackCount := 0, 0
	for pageNum := 1; pageNum <= 5; pageNum++ {
		alarms, _, err := helper.FilterEntityValue(ctx, map[string]any{
			"_entityName":    "alarm",
			"_entityPkgPath": "/deviceManagement",
			"pagination":     map[string]any{"pageSize": 100, "pageNum": pageNum},
		})
		if err != nil {
			return err
		}
		for _, row := range alarms {
			if severity != "" && fmt.Sprint(row["severity"]) != severity {
				continue
			}
			switch fmt.Sprint(row["status"]) {
			case "open":
				openCount++
			case "acknowledged":
				ackCount++
			}
		}
		if len(alarms) < 100 {
			break
		}
	}
	output["mutations"] = []map[string]any{}
	output["result"] = map[string]any{
		"severity":          severity,
		"openCount":         openCount,
		"acknowledgedCount": ackCount,
		"matchedCount":      openCount + ackCount,
		"summary":           fmt.Sprintf("巡检完成：待确认 %d 条，处理中 %d 条", openCount, ackCount),
	}
	return nil
}
