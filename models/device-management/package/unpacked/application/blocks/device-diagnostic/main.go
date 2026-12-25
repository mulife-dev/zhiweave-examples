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
	alarms, _, err := helper.FilterEntityValue(ctx, map[string]any{
		"_entityName":    "alarm",
		"_entityPkgPath": "/deviceManagement",
		"_pageNum":       1,
		"_pageSize":      50,
	})
	if err != nil {
		return err
	}
	openCount := 0
	for _, row := range alarms {
		if extractRef(row["device"]) == deviceID && fmt.Sprint(row["status"]) != "resolved" {
			openCount++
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
