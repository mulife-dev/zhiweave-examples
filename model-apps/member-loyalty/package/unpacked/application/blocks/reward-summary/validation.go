package block

import "fmt"

func countPendingRewards(rows []map[string]any) int {
	pending := 0
	for _, row := range rows {
		if fmt.Sprint(row["status"]) == "pending" {
			pending++
		}
	}
	return pending
}
