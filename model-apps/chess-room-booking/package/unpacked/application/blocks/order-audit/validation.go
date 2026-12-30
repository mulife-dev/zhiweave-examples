package block

import "fmt"

func countPendingOrders(rows []map[string]any) int {
	pending := 0
	for _, row := range rows {
		if fmt.Sprint(row["status"]) == "pending_confirmation" {
			pending++
		}
	}
	return pending
}
