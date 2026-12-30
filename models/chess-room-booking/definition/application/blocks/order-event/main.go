package block

import (
	"context"
	"fmt"
	"strconv"
	"strings"
)

func actionEventSpec(action string) (string, string, string, string, bool) {
	switch action {
	case "confirm":
		return "order_confirmed", "confirmed", "active", "", true
	case "reject":
		return "order_rejected", "merchant_rejected", "released", "商户拒单释放房间占用", true
	case "expire":
		return "order_expired", "pending_expired", "released", "待确认超时释放房间占用", true
	case "check-in":
		return "checked_in", "in_use", "active", "", true
	case "complete":
		return "order_completed", "completed", "released", "结账离店释放房间占用", true
	case "mark-no-show":
		return "marked_no_show", "no_show", "released", "标记爽约释放房间占用", true
	case "cancel-by-customer":
		return "canceled_by_customer", "customer_canceled", "released", "客户取消释放房间占用", true
	case "cancel-by-merchant":
		return "canceled_by_merchant", "merchant_canceled", "released", "商户取消释放房间占用", true
	default:
		return "", "", "", "", false
	}
}

func extractIDString(raw any) string {
	switch v := raw.(type) {
	case map[string]any:
		return extractIDString(v["id"])
	case nil:
		return ""
	default:
		text := strings.TrimSpace(fmt.Sprint(v))
		if text == "<nil>" || text == "0" {
			return ""
		}
		return text
	}
}

func parseVersionInt(raw any) (int64, error) {
	switch v := raw.(type) {
	case int:
		return int64(v), nil
	case int64:
		return v, nil
	case float64:
		return int64(v), nil
	default:
		n, err := strconv.ParseInt(strings.TrimSpace(fmt.Sprint(v)), 10, 64)
		if err != nil {
			return 0, fmt.Errorf("订单版本无效")
		}
		return n, nil
	}
}

func normalizeRFC3339UTC(raw any) string {
	text := strings.TrimSpace(fmt.Sprint(raw))
	if text == "" || text == "<nil>" {
		return ""
	}
	if len(text) >= 19 && text[10] == ' ' && !strings.Contains(text, "T") {
		text = text[:10] + "T" + text[11:]
	}
	if !strings.HasSuffix(text, "Z") && !strings.Contains(text[10:], "+") && !strings.Contains(text[10:], "-") {
		text += "Z"
	}
	return text
}

func Handle(ctx context.Context, input map[string]any, output map[string]any) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	action, _ := input["action"].(string)
	eventType, toStatus, occState, defaultReleaseReason, ok := actionEventSpec(action)
	if !ok {
		output["mutations"] = []map[string]any{}
		return nil
	}
	record, ok := input["record"].(map[string]any)
	if !ok {
		return fmt.Errorf("缺少预订订单记录")
	}
	orderID := extractIDString(record["id"])
	if orderID == "" {
		return fmt.Errorf("预订订单缺少主键标识")
	}
	orderNo := strings.TrimSpace(fmt.Sprint(record["orderNo"]))
	if orderNo == "" || orderNo == "<nil>" {
		orderNo = orderID
	}
	ver, err := parseVersionInt(record["version"])
	if err != nil || ver < 1 {
		return fmt.Errorf("预订订单版本无效")
	}
	fromStatus, _ := record["status"].(string)

	actInput, _ := input["input"].(map[string]any)
	occurredAt := ""
	if actInput != nil {
		occurredAt = normalizeRFC3339UTC(actInput["occurredAt"])
	}
	if occurredAt == "" {
		occurredAt = normalizeRFC3339UTC(record["updatedAt"])
	}
	if occurredAt == "" {
		occurredAt = normalizeRFC3339UTC(record["createdAt"])
	}
	if occurredAt == "" {
		occurredAt = normalizeRFC3339UTC(record["startAt"])
	}
	if occurredAt == "" {
		return fmt.Errorf("预订订单缺少事件发生时间")
	}

	actorSubject, _ := input["subject"].(string)
	actorSubject = strings.TrimSpace(actorSubject)
	if actorSubject == "" {
		actorSubject = "apps:operator"
	}

	var reason any
	reasonText := ""
	if actInput != nil {
		for _, k := range []string{"actionReason", "cancelReason"} {
			if s, ok := actInput[k].(string); ok && strings.TrimSpace(s) != "" {
				reasonText = strings.TrimSpace(s)
				reason = reasonText
				break
			}
		}
	}

	seq := int64(100) + ver
	intakeKey := fmt.Sprintf("ACT-%s-%d", orderNo, ver)
	operationID := fmt.Sprintf("ACT-%s-%s-%d", orderNo, action, ver)

	eventFields := map[string]any{
		"orderId":       map[string]any{"id": orderID},
		"eventSequence": seq,
		"eventType":     eventType,
		"toStatus":      toStatus,
		"actorSubject":  actorSubject,
		"occurredAt":    occurredAt,
		"operationId":   operationID,
		"intakeKey":     intakeKey,
	}
	if strings.TrimSpace(fromStatus) != "" {
		eventFields["fromStatus"] = fromStatus
	}
	if reason != nil {
		eventFields["reason"] = reason
	}

	mutations := []map[string]any{
		{
			"entity":    "/chessRoomBooking/orderEvent",
			"operation": "insert",
			"fields":    eventFields,
		},
	}

	merchantID := extractIDString(record["merchantId"])
	storeID := extractIDString(record["storeId"])
	roomID := extractIDString(record["roomId"])
	startAt := normalizeRFC3339UTC(record["startAt"])
	endAt := normalizeRFC3339UTC(record["endAt"])
	if merchantID != "" && storeID != "" && roomID != "" && startAt != "" && endAt != "" {
		duration, _ := parseVersionInt(record["durationMinutes"])
		if duration < 15 {
			duration = 60
		}
		occFields := map[string]any{
			"merchantId":         map[string]any{"id": merchantID},
			"storeId":            map[string]any{"id": storeID},
			"roomId":             map[string]any{"id": roomID},
			"orderId":            map[string]any{"id": orderID},
			"allocationRevision": seq,
			"startAt":            startAt,
			"endAt":              endAt,
			"durationMinutes":    duration,
			"isPeakWindow":       false,
			"state":              occState,
			"intakeKey":          intakeKey,
		}
		if occState == "released" {
			occFields["releasedAt"] = occurredAt
			if reasonText != "" {
				occFields["releaseReason"] = reasonText
			} else {
				occFields["releaseReason"] = defaultReleaseReason
			}
		}
		mutations = append(mutations, map[string]any{
			"entity":    "/chessRoomBooking/roomOccupancy",
			"operation": "insert",
			"fields":    occFields,
		})
	}

	output["mutations"] = mutations
	return nil
}
