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
	memberID, bonusPoints, err := parseTierPreviewInput(record, input["input"])
	if err != nil {
		return err
	}
	memberRow := map[string]any{}
	if err := helper.QueryEntityValue(ctx, map[string]any{
		"_entityName":    "member",
		"_entityPkgPath": "/memberLoyalty",
		"id":             memberID,
	}, memberRow); err != nil {
		return err
	}
	balance := parseFloat(memberRow["pointsBalance"])
	projected := balance + float64(bonusPoints)
	output["mutations"] = []map[string]any{}
	output["result"] = map[string]any{
		"memberNo":        fmt.Sprint(memberRow["memberNo"]),
		"currentTier":     fmt.Sprint(memberRow["tier"]),
		"bonusPoints":     bonusPoints,
		"projectedPoints": projected,
		"suggestedTier":   tierForPoints(projected),
	}
	return nil
}
