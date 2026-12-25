package block

import (
	"context"
	"fmt"
	"strconv"
	"strings"
)

func actionEventSpec(action string) (string, string, bool) {
	switch action {
	case "confirm":
		return "order_confirmed", "confirmed", true
	case "reject":
		return "order_rejected", "merchant_rejected", true
	case "expire":
		return "order_expired", "pending_expired", true
	case "check-in":
		return "checked_in", "in_use", true
	case "complete":
		return "order_completed", "completed", true
	case "mark-no-show":
		return "marked_no_show", "no_show", true
	case "cancel-by-customer":
		return "canceled_by_customer", "customer_canceled", true
	case "cancel-by-merchant":
		return "canceled_by_merchant", "merchant_canceled", true
	default:
		return "", "", false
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
		if text == "<nil>" {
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
	eventType, toStatus, ok := actionEventSpec(action)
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
	occurredAt := normalizeRFC3339UTC(record["startAt"])
	if occurredAt == "" {
		return fmt.Errorf("预订订单缺少开始时间")
	}
	actorSubject, _ := input["subject"].(string)
	actorSubject = strings.TrimSpace(actorSubject)
	if actorSubject == "" {
		actorSubject = "apps:operator"
	}

	var reason any
	if actInput, ok := input["input"].(map[string]any); ok {
		for _, k := range []string{"actionReason", "cancelReason"} {
			if s, ok := actInput[k].(string); ok && strings.TrimSpace(s) != "" {
				reason = strings.TrimSpace(s)
				break
			}
		}
	}

	seq := int64(100) + ver
	intakeKey := fmt.Sprintf("ACT-%s-%d", orderNo, ver)
	operationID := fmt.Sprintf("ACT-%s-%s-%d", orderNo, action, ver)

	fields := map[string]any{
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
		fields["fromStatus"] = fromStatus
	}
	if reason != nil {
		fields["reason"] = reason
	}

	output["mutations"] = []map[string]any{
		{
			"entity":    "/chessRoomBooking/orderEvent",
			"operation": "insert",
			"fields":    fields,
		},
	}
	return nil
}
