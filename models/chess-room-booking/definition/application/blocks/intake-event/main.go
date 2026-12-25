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
	output["items"] = []any{
		map[string]any{
			"status":        validated.status,
			"eventSequence": validated.eventSequence,
			"eventType":     validated.eventType,
			"actorSubject":  validated.actorSubject,
			"reason":        validated.reason,
		},
	}
	return nil
}
