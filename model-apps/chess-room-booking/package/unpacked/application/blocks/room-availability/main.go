package block

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/muidea/magicBase/internal/modules/blocks/interpreter/pkg/helper"
)

func parseRevision(raw any) int64 {
	if raw == nil {
		return 0
	}
	switch v := raw.(type) {
	case int:
		return int64(v)
	case int64:
		return v
	case float64:
		return int64(v)
	default:
		n, err := strconv.ParseInt(strings.TrimSpace(fmt.Sprint(v)), 10, 64)
		if err != nil {
			return 0
		}
		return n
	}
}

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
	type latestOcc struct {
		rev   int64
		state string
	}
	latestByOrder := map[string]latestOcc{}
	for pageNum := 1; pageNum <= 10; pageNum++ {
		occupancies, _, err := helper.FilterEntityValue(ctx, map[string]any{
			"_entityName":    "roomOccupancy",
			"_entityPkgPath": "/chessRoomBooking",
			"params":         map[string]any{"roomId": roomID},
			"pagination":     map[string]any{"pageSize": 100, "pageNum": pageNum},
		})
		if err != nil {
			return err
		}
		for _, row := range occupancies {
			if refID(row["roomId"]) != roomID {
				continue
			}
			key := refID(row["orderId"])
			if key == "" {
				key = refID(row["id"])
			}
			if key == "" {
				continue
			}
			rev := parseRevision(row["allocationRevision"])
			cur, exists := latestByOrder[key]
			if !exists || rev >= cur.rev {
				latestByOrder[key] = latestOcc{rev: rev, state: fmt.Sprint(row["state"])}
			}
		}
		if len(occupancies) < 100 {
			break
		}
	}
	activeCount := 0
	for _, occ := range latestByOrder {
		if occ.state == "active" {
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
