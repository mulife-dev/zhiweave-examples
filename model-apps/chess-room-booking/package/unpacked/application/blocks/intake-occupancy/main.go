package block

import (
	"context"
	"fmt"
)

func Handle(ctx context.Context, input map[string]any, output map[string]any) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	record, ok := input["record"].(map[string]any)
	if !ok {
		return fmt.Errorf("缺少渠道预订接入记录")
	}
	validated, err := validateIntake(record)
	if err != nil {
		return err
	}
	state := "released"
	if validated.status == "pending_confirmation" || validated.status == "confirmed" || validated.status == "in_use" {
		state = "active"
	}
	output["items"] = []any{
		map[string]any{
			"state":              state,
			"allocationRevision": validated.allocRev,
			"durationMinutes":    validated.durationMinutes,
			"isPeakWindow":       validated.isPeakWindow,
		},
	}
	return nil
}
