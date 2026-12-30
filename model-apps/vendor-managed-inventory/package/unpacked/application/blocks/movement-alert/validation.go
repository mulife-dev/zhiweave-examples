package block

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

func parsePositiveInt(val any, field string) (int64, error) {
	if _, isStr := val.(string); isStr {
		return 0, fmt.Errorf("%s 不能为字符串", field)
	}
	n, err := strconv.ParseInt(fmt.Sprint(val), 10, 64)
	if err != nil || n < 1 {
		return 0, fmt.Errorf("%s 必须为正整数", field)
	}
	return n, nil
}

func parsePositiveFloat(val any, field string) (float64, error) {
	if _, isStr := val.(string); isStr {
		return 0, fmt.Errorf("%s 不能为字符串", field)
	}
	f, err := strconv.ParseFloat(fmt.Sprint(val), 64)
	if err != nil || math.IsNaN(f) || math.IsInf(f, 0) || f <= 0 {
		return 0, fmt.Errorf("%s 必须为正数", field)
	}
	return f, nil
}

func validateMovement(record map[string]any) (string, string, int64, float64, error) {
	lineNo, _ := record["lineNo"].(string)
	if strings.TrimSpace(lineNo) == "" || len(lineNo) > 64 {
		return "", "", 0, 0, fmt.Errorf("流水单号无效")
	}
	direction, _ := record["direction"].(string)
	if direction != "in" && direction != "out" && direction != "adjust" {
		return "", "", 0, 0, fmt.Errorf("变动方向无效")
	}
	qty, err := parsePositiveInt(record["quantity"], "quantity")
	if err != nil {
		return "", "", 0, 0, err
	}
	price, err := parsePositiveFloat(record["unitPrice"], "unitPrice")
	if err != nil {
		return "", "", 0, 0, err
	}
	return lineNo, direction, qty, price, nil
}
