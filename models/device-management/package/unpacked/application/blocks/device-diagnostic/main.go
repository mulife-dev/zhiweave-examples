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
	record, _ := input["record"].(map[string]any)
	deviceID, mode, note, err := parseDiagnosticInput(record, input["input"])
	if err != nil {
		return err
	}
	deviceRow := map[string]any{}
	if err := helper.QueryEntityValue(ctx, map[string]any{
		"_entityName":    "device",
		"_entityPkgPath": "/deviceManagement",
		"id":             deviceID,
	}, deviceRow); err != nil {
		return err
	}
	openCount := 0
	for pageNum := 1; pageNum <= 5; pageNum++ {
		alarms, _, err := helper.FilterEntityValue(ctx, map[string]any{
			"_entityName":    "alarm",
			"_entityPkgPath": "/deviceManagement",
			"params":         map[string]any{"device": deviceID},
			"pagination":     map[string]any{"pageSize": 100, "pageNum": pageNum},
		})
		if err != nil {
			return err
		}
		for _, row := range alarms {
			if extractRef(row["device"]) == deviceID && fmt.Sprint(row["status"]) != "resolved" {
				openCount++
			}
		}
		if len(alarms) < 100 {
			break
		}
	}
	output["mutations"] = []map[string]any{}
	output["result"] = map[string]any{
		"deviceCode":      fmt.Sprint(deviceRow["code"]),
		"lifecycleStatus": fmt.Sprint(deviceRow["lifecycleStatus"]),
		"openAlarmCount":  openCount,
		"mode":            mode,
		"note":            note,
		"status":          "checked",
	}
	return nil
}
