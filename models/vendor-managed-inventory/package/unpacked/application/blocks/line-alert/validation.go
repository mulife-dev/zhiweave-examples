package block

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

func validateLine(record map[string]any) (string, int64, float64, error) {
	itemCode, _ := record["itemCode"].(string)
	if strings.TrimSpace(itemCode) == "" || len(itemCode) > 64 {
		return "", 0, 0, fmt.Errorf("明细编码无效")
	}
	if _, isStr := record["quantity"].(string); isStr {
		return "", 0, 0, fmt.Errorf("订购数量无效")
	}
	qty, err := strconv.ParseInt(fmt.Sprint(record["quantity"]), 10, 64)
	if err != nil || qty < 1 {
		return "", 0, 0, fmt.Errorf("订购数量必须为正整数")
	}
	if _, isStr := record["subtotal"].(string); isStr {
		return "", 0, 0, fmt.Errorf("行小计无效")
	}
	subtotal, err := strconv.ParseFloat(fmt.Sprint(record["subtotal"]), 64)
	if err != nil || math.IsNaN(subtotal) || math.IsInf(subtotal, 0) || subtotal <= 0 {
		return "", 0, 0, fmt.Errorf("行小计必须为正数")
	}
	return itemCode, qty, subtotal, nil
}
