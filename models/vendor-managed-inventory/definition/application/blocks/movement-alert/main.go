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
		return fmt.Errorf("缺少出入库流水记录")
	}
	lineNo, direction, qty, price, err := validateMovement(record)
	if err != nil {
		return err
	}
	totalValue := float64(qty) * price
	triggered := (direction == "in" && qty >= 100) || (direction == "out" && qty >= 50) || totalValue >= 5000.0
	if !triggered {
		output["items"] = []any{map[string]any{
			"op":       "resolve",
			"severity": "info",
			"message":  fmt.Sprintf("流水 %s(%s) 数量 %d 库存恢复平稳", lineNo, direction, qty),
		}}
		return nil
	}
	severity := "warning"
	if qty >= 500 || totalValue >= 20000.0 {
		severity = "critical"
	}
	output["items"] = []any{map[string]any{
		"op":       "insert",
		"severity": severity,
		"message":  fmt.Sprintf("流水 %s(%s) 数量 %d 总额 %.2f 触发库存异动告警", lineNo, direction, qty, totalValue),
	}}
	return nil
}
