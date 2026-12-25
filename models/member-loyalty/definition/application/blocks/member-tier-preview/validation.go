package block

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

func parseFloat(v any) float64 {
	f, _ := strconv.ParseFloat(strings.TrimSpace(fmt.Sprint(v)), 64)
	return f
}

func tierForPoints(pts float64) string {
	switch {
	case pts >= 1000:
		return "platinum"
	case pts >= 500:
		return "gold"
	case pts >= 100:
		return "silver"
	default:
		return "standard"
	}
}

func parseTierPreviewInput(record map[string]any, rawInput any) (string, int64, error) {
	idVal := strings.TrimSpace(fmt.Sprint(record["id"]))
	if record["id"] == nil || idVal == "" {
		return "", 0, fmt.Errorf("缺少会员主键")
	}
	var bonus int64
	if params, ok := rawInput.(map[string]any); ok && params["bonusPoints"] != nil {
		switch n := params["bonusPoints"].(type) {
		case float64:
			bonus = int64(n)
		case int64:
			bonus = n
		case json.Number:
			bonus, _ = n.Int64()
		default:
			bonus, _ = strconv.ParseInt(fmt.Sprint(n), 10, 64)
		}
	}
	return idVal, bonus, nil
}
