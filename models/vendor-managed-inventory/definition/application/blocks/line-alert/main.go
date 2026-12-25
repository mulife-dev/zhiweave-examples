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
		return fmt.Errorf("缺少补货订单明细记录")
	}
	itemCode, qty, subtotal, err := validateLine(record)
	if err != nil {
		return err
	}
	if subtotal < 1000.0 {
		output["items"] = []any{}
		return nil
	}
	severity := "warning"
	if subtotal >= 5000.0 {
		severity = "critical"
	}
	output["items"] = []any{map[string]any{
		"severity": severity,
		"message":  fmt.Sprintf("补货明细 %s 数量 %d 小计 %.2f 触发大额预警", itemCode, qty, subtotal),
	}}
	return nil
}
