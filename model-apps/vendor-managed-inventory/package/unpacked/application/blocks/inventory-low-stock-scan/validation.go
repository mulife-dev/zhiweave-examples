package block

import "fmt"

func countInventoryAlerts(rows []map[string]any) (int, int) {
	lowCount, oosCount := 0, 0
	for _, row := range rows {
		switch fmt.Sprint(row["status"]) {
		case "low_stock":
			lowCount++
		case "out_of_stock":
			oosCount++
		}
	}
	return lowCount, oosCount
}
