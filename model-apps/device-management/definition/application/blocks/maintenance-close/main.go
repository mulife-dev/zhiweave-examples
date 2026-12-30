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
	if action != "start" && action != "close" {
		output["mutations"] = []map[string]any{}
		return nil
	}
	record, ok := input["record"].(map[string]any)
	if !ok {
		return fmt.Errorf("缺少维保工单记录")
	}
	code, deviceID, alarmID, err := validateCloseRecord(record)
	if err != nil {
		return err
	}

	mutations := []map[string]any{}
	deviceRow := map[string]any{}
	if err := helper.QueryEntityValue(ctx, map[string]any{
		"_entityName":    "device",
		"_entityPkgPath": "/deviceManagement",
		"id":             deviceID,
	}, deviceRow); err != nil {
		return err
	}
	lifecycle, _ := deviceRow["lifecycleStatus"].(string)

	if action == "start" {
		if lifecycle == "running" || lifecycle == "standby" {
			reason := "维保工单开工进入维护"
			if code != "" {
				reason = fmt.Sprintf("维保工单 %s 开工进入维护", code)
			}
			mutations = append(mutations, map[string]any{
				"entity":          "/deviceManagement/device",
				"operation":       "action",
				"action":          "enter-maintenance",
				"id":              deviceID,
				"expectedVersion": fmt.Sprint(deviceRow["version"]),
				"fields": map[string]any{
					"actionReason": reason,
				},
			})
		}
		output["mutations"] = mutations
		return nil
	}

	if lifecycle == "maintenance" {
		mutations = append(mutations, map[string]any{
			"entity":          "/deviceManagement/device",
			"operation":       "action",
			"action":          "activate",
			"id":              deviceID,
			"expectedVersion": fmt.Sprint(deviceRow["version"]),
		})
	}

	if alarmID != "" {
		alarmRow := map[string]any{}
		if err := helper.QueryEntityValue(ctx, map[string]any{
			"_entityName":    "alarm",
			"_entityPkgPath": "/deviceManagement",
			"id":             alarmID,
		}, alarmRow); err != nil {
			return err
		}
		alarmStatus, _ := alarmRow["status"].(string)
		if alarmStatus == "open" || alarmStatus == "acknowledged" {
			resolution := "维保工单闭环自动恢复"
			if code != "" {
				resolution = fmt.Sprintf("维保工单 %s 闭环自动恢复", code)
			}
			mutations = append(mutations, map[string]any{
				"entity":          "/deviceManagement/alarm",
				"operation":       "action",
				"action":          "resolve",
				"id":              alarmID,
				"expectedVersion": fmt.Sprint(alarmRow["version"]),
				"fields": map[string]any{
					"resolution": resolution,
				},
			})
		}
	}

	output["mutations"] = mutations
	return nil
}
