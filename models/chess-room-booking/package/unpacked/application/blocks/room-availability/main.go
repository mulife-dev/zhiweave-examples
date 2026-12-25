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
	roomID, note, err := parseAvailabilityInput(record, input["input"])
	if err != nil {
		return err
	}
	roomRow := map[string]any{}
	if err := helper.QueryEntityValue(ctx, map[string]any{
		"_entityName":    "room",
		"_entityPkgPath": "/chessRoomBooking",
		"id":             roomID,
	}, roomRow); err != nil {
		return err
	}
	occupancies, _, err := helper.FilterEntityValue(ctx, map[string]any{
		"_entityName":    "roomOccupancy",
		"_entityPkgPath": "/chessRoomBooking",
		"_pageNum":       1,
		"_pageSize":      50,
	})
	if err != nil {
		return err
	}
	activeCount := 0
	for _, row := range occupancies {
		if refID(row["roomId"]) == roomID && fmt.Sprint(row["state"]) == "active" {
			activeCount++
		}
	}
	output["mutations"] = []map[string]any{}
	output["result"] = map[string]any{
		"roomCode":             fmt.Sprint(roomRow["code"]),
		"availability":         fmt.Sprint(roomRow["availability"]),
		"activeOccupancyCount": activeCount,
		"note":                 note,
	}
	return nil
}
