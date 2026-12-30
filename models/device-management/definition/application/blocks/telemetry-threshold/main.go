package block

import (
	"context"
	"fmt"

	"github.com/muidea/magicBase/internal/modules/blocks/interpreter/pkg/helper"
)

func applyCategoryOverrides(ctx context.Context, record map[string]any, rules []map[string]any) {
	deviceID := extractRefID(record["device"])
	if deviceID == "" {
		return
	}
	deviceRow := map[string]any{}
	if err := helper.QueryEntityValue(ctx, map[string]any{
		"_entityName":    "device",
		"_entityPkgPath": "/deviceManagement",
		"id":             deviceID,
	}, deviceRow); err != nil {
		return
	}
	categoryID := extractRefID(deviceRow["category"])
	if categoryID == "" {
		return
	}
	catRow := map[string]any{}
	if err := helper.QueryEntityValue(ctx, map[string]any{
		"_entityName":    "category",
		"_entityPkgPath": "/deviceManagement",
		"id":             categoryID,
	}, catRow); err != nil {
		return
	}
	for _, rule := range rules {
		metric, _ := rule["metric"].(string)
		switch metric {
		case "temperature":
			applyRuleBoundOverride(rule, catRow["tempLower"], catRow["tempUpper"])
		case "vibration":
			applyRuleBoundOverride(rule, nil, catRow["vibrationUpper"])
		case "loadPercent":
			applyRuleBoundOverride(rule, catRow["loadLower"], catRow["loadUpper"])
		}
	}
}

func Handle(ctx context.Context, input map[string]any, output map[string]any) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	record, ok := input["record"].(map[string]any)
	if !ok {
		return fmt.Errorf("缺少测量记录")
	}
	rawRules, ok := input["rules"].([]any)
	if !ok || len(rawRules) == 0 || len(rawRules) > 3 {
		return fmt.Errorf("规则必须包含一至三个指标")
	}
	parsedRules := make([]map[string]any, 0, len(rawRules))
	keys := map[string]bool{}
	metrics := map[string]bool{}
	for _, item := range rawRules {
		if err := ctx.Err(); err != nil {
			return err
		}
		ruleMap, err := validateRule(item, keys, metrics)
		if err != nil {
			return err
		}
		parsedRules = append(parsedRules, ruleMap)
	}
	applyCategoryOverrides(ctx, record, parsedRules)

	alarms := []any{}
	for _, rule := range parsedRules {
		if err := ctx.Err(); err != nil {
			return err
		}
		metric, _ := rule["metric"].(string)
		if record[metric] == nil {
			continue
		}
		value, err := number(record[metric])
		if err != nil {
			return err
		}
		direction := "normal"
		op := "resolve"
		hasLower, _ := rule["hasLower"].(bool)
		lower, _ := rule["lowerNum"].(float64)
		hasUpper, _ := rule["hasUpper"].(bool)
		upper, _ := rule["upperNum"].(float64)
		if hasLower && value < lower {
			direction = "below"
			op = "insert"
		}
		if hasUpper && value > upper {
			direction = "above"
			op = "insert"
		}
		alarms = append(alarms, map[string]any{
			"op": op, "ruleKey": rule["key"], "ruleVersion": rule["version"], "metric": metric, "direction": direction,
			"title":         alarmTitle(metric, direction),
			"observedValue": value, "lower": rule["rawLower"], "upper": rule["rawUpper"], "severity": rule["severity"], "unit": rule["unit"],
		})
	}
	output["alarms"] = alarms
	return nil
}
