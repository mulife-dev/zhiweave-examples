package block

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

func parseFloat(val any) float64 {
	if val == nil {
		return 0
	}
	f, err := strconv.ParseFloat(strings.TrimSpace(fmt.Sprint(val)), 64)
	if err != nil || math.IsNaN(f) || math.IsInf(f, 0) {
		return 0
	}
	return f
}

func parseAdjustPointsInput(record map[string]any, rawInput any) (string, float64, string, string, string, error) {
	memberID := strings.TrimSpace(fmt.Sprint(record["id"]))
	if record["id"] == nil || memberID == "" || memberID == "<nil>" || memberID == "0" {
		return "", 0, "", "", "", fmt.Errorf("缺少会员主键")
	}
	params, ok := rawInput.(map[string]any)
	if !ok || params == nil {
		return "", 0, "", "", "", fmt.Errorf("缺少积分调整参数")
	}
	if _, isStr := params["deltaPoints"].(string); isStr {
		return "", 0, "", "", "", fmt.Errorf("变动积分不能为字符串")
	}
	delta, err := strconv.ParseFloat(strings.TrimSpace(fmt.Sprint(params["deltaPoints"])), 64)
	if err != nil || math.IsNaN(delta) || math.IsInf(delta, 0) || delta == 0 {
		return "", 0, "", "", "", fmt.Errorf("变动积分必须为非零数值")
	}
	delta = math.Round(delta*100) / 100
	if delta < -1000000 || delta > 1000000 {
		return "", 0, "", "", "", fmt.Errorf("变动积分超出单次允许范围 [-1000000, 1000000]")
	}
	reason, _ := params["reason"].(string)
	reason = strings.TrimSpace(reason)
	if reason == "" || len([]rune(reason)) > 256 {
		return "", 0, "", "", "", fmt.Errorf("变动原因不能为空且不超过 256 字符")
	}
	extOrder, _ := params["externalOrderNo"].(string)
	extOrder = strings.TrimSpace(extOrder)
	occurredAt, _ := params["occurredAt"].(string)
	occurredAt = strings.TrimSpace(occurredAt)
	return memberID, delta, reason, extOrder, occurredAt, nil
}
