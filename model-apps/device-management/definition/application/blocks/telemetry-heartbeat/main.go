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
		return fmt.Errorf("缺少遥测采集记录")
	}
	if err := validateHeartbeatRecord(record); err != nil {
		return err
	}
	output["heartbeats"] = []any{
		map[string]any{
			"connectionStatus": "online",
		},
	}
	return nil
}
