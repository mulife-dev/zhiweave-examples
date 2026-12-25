package block

import (
	"context"
	"fmt"
)

func Handle(ctx context.Context, input map[string]any, output map[string]any) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	record, ok := input["record"].(map[string]any)
	if !ok {
		return fmt.Errorf("缺少测量记录")
	}
	rules, ok := input["rules"].([]any)
	if !ok || len(rules) == 0 || len(rules) > 3 {
		return fmt.Errorf("规则必须包含一至三个指标")
	}
	alarms := []any{}
	keys := map[string]bool{}
	metrics := map[string]bool{}
	for _, item := range rules {
		if err := ctx.Err(); err != nil {
			return err
		}
		rule, err := validateRule(item, keys, metrics)
		if err != nil {
			return err
		}
		if record[rule.Metric] == nil {
			continue
		}
		value, err := number(record[rule.Metric])
		if err != nil {
			return err
		}
		direction := "normal"
		op := "resolve"
		if rule.HasLower && value < rule.Lower {
			direction = "below"
			op = "insert"
		}
		if rule.HasUpper && value > rule.Upper {
			direction = "above"
			op = "insert"
		}
		alarms = append(alarms, map[string]any{
			"op": op, "ruleKey": rule.Key, "ruleVersion": rule.Version, "metric": rule.Metric, "direction": direction,
			"title": alarmTitle(rule.Metric, direction),
			"observedValue": value, "lower": rule.RawLower, "upper": rule.RawUpper, "severity": rule.Severity, "unit": rule.Unit,
		})
	}
	output["alarms"] = alarms
	return nil
}
