package block

import (
	"fmt"
	"strconv"
	"strings"
)

func isAsciiUpperOrDigit(b byte) bool {
	return (b >= 'A' && b <= 'Z') || (b >= '0' && b <= '9')
}

func isIntakeKeyChar(b byte) bool {
	return isAsciiUpperOrDigit(b) || b == '_' || b == '-'
}

func validIntakeKey(key string) bool {
	if len(key) < 4 || len(key) > 128 || !isAsciiUpperOrDigit(key[0]) {
		return false
	}
	for i := 1; i < len(key); i++ {
		if !isIntakeKeyChar(key[i]) {
			return false
		}
	}
	return true
}

func intVal(value any) (int64, bool) {
	switch v := value.(type) {
	case int:
		return int64(v), true
	case int64:
		return v, true
	case float64:
		n := int64(v)
		if float64(n) != v {
			return 0, false
		}
		return n, true
	case string, bool, nil:
		return 0, false
	default:
		n, err := strconv.ParseInt(fmt.Sprint(v), 10, 64)
		if err != nil {
			return 0, false
		}
		return n, true
	}
}

func epochMinutesAndHour(y, m, d, hh, mm int64) (int64, int64) {
	year := y
	if m <= 2 {
		year--
	}
	era := year / 400
	yoe := year - era*400
	var mAdj int64
	if m > 2 {
		mAdj = m - 3
	} else {
		mAdj = m + 9
	}
	doy := (153*mAdj+2)/5 + d - 1
	doe := yoe*365 + yoe/4 - yoe/100 + doy
	days := era*146097 + doe - 719468
	return days*1440 + hh*60 + mm, hh
}

type parsedUTC struct {
	canonical string
	epochMin  int64
	sec       int64
	hour      int64
}

func parseUTC(value any) (parsedUTC, error) {
	text, ok := value.(string)
	if !ok || !strings.HasSuffix(text, "Z") || len(text) < 20 || text[4] != '-' || text[7] != '-' || text[10] != 'T' || text[13] != ':' || text[16] != ':' {
		return parsedUTC{}, fmt.Errorf("时间必须是UTC毫秒精度时间点")
	}
	fraction := ""
	if len(text) > 20 {
		if text[19] != '.' || len(text) > 24 || len(text) < 22 {
			return parsedUTC{}, fmt.Errorf("时间精度无效")
		}
		fraction = text[20 : len(text)-1]
	}
	for _, pos := range []int{0, 1, 2, 3, 5, 6, 8, 9, 11, 12, 14, 15, 17, 18} {
		if text[pos] < '0' || text[pos] > '9' {
			return parsedUTC{}, fmt.Errorf("时间包含非法字符")
		}
	}
	for i := 0; i < len(fraction); i++ {
		if fraction[i] < '0' || fraction[i] > '9' {
			return parsedUTC{}, fmt.Errorf("毫秒精度无效")
		}
	}
	year, _ := strconv.Atoi(text[0:4])
	month, _ := strconv.Atoi(text[5:7])
	day, _ := strconv.Atoi(text[8:10])
	hour, _ := strconv.Atoi(text[11:13])
	minute, _ := strconv.Atoi(text[14:16])
	second, _ := strconv.Atoi(text[17:19])
	if month < 1 || month > 12 || day < 1 || hour > 23 || minute > 59 || second > 59 {
		return parsedUTC{}, fmt.Errorf("时间范围无效")
	}
	days := []int{0, 31, 28, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31}
	maxDay := days[month]
	if month == 2 && (year%400 == 0 || (year%4 == 0 && year%100 != 0)) {
		maxDay = 29
	}
	if day > maxDay {
		return parsedUTC{}, fmt.Errorf("日期无效")
	}
	epMin, hr := epochMinutesAndHour(int64(year), int64(month), int64(day), int64(hour), int64(minute))
	return parsedUTC{
		canonical: text[:19] + "." + fraction + strings.Repeat("0", 3-len(fraction)) + "Z",
		epochMin:  epMin,
		sec:       int64(second),
		hour:      hr,
	}, nil
}

type intakeValidated struct {
	status          string
	allocRev        int64
	durationMinutes int64
	isPeakWindow    bool
	eventSequence   int64
	eventType       string
	actorSubject    string
	reason          string
}

func validateIntake(record map[string]any) (intakeValidated, error) {
	key, _ := record["intakeKey"].(string)
	if !validIntakeKey(key) {
		return intakeValidated{}, fmt.Errorf("接入幂等键不符合业务编码规范")
	}
	status, _ := record["status"].(string)
	switch status {
	case "pending_confirmation", "confirmed", "in_use", "merchant_rejected", "customer_canceled", "merchant_canceled", "pending_expired", "completed", "no_show":
	default:
		return intakeValidated{}, fmt.Errorf("未知预订状态")
	}
	allocRev, ok := intVal(record["allocationRevision"])
	if !ok || allocRev < 1 || allocRev > 999 {
		return intakeValidated{}, fmt.Errorf("占用修订序号无效")
	}
	evtSeq, ok := intVal(record["eventSequence"])
	if !ok || evtSeq < 1 || evtSeq > 9999 {
		return intakeValidated{}, fmt.Errorf("事件序号无效")
	}
	evtType, _ := record["eventType"].(string)
	switch evtType {
	case "order_created", "order_confirmed", "order_rejected", "order_expired", "checked_in", "order_completed", "marked_no_show", "canceled_by_customer", "canceled_by_merchant", "channel_sync":
	default:
		return intakeValidated{}, fmt.Errorf("未知订单事件类型")
	}
	actor, ok := record["actorSubject"].(string)
	if !ok || strings.TrimSpace(actor) == "" || len(actor) > 256 {
		return intakeValidated{}, fmt.Errorf("触发主体无效")
	}
	reasonText := "渠道状态同步快照"
	if rawReason, present := record["reason"]; present && rawReason != nil {
		rs, ok := rawReason.(string)
		if !ok || len(rs) > 512 {
			return intakeValidated{}, fmt.Errorf("变更原因文本无效")
		}
		if strings.TrimSpace(rs) != "" {
			reasonText = rs
		}
	}
	start, err := parseUTC(record["startAt"])
	if err != nil {
		return intakeValidated{}, err
	}
	end, err := parseUTC(record["endAt"])
	if err != nil {
		return intakeValidated{}, err
	}
	if start.canonical >= end.canonical {
		return intakeValidated{}, fmt.Errorf("开始必须早于结束")
	}
	durMin := end.epochMin - start.epochMin
	if end.sec > start.sec && durMin == 0 {
		durMin = 1
	}
	if durMin < 15 || durMin > 1440 {
		return intakeValidated{}, fmt.Errorf("占用时长超出 15..1440 分钟业务窗口")
	}
	pending := status == "pending_confirmation" || status == "pending_expired"
	holdCanonical := ""
	if pending {
		hold, err := parseUTC(record["holdUntil"])
		if err != nil {
			return intakeValidated{}, err
		}
		if hold.canonical > start.canonical {
			return intakeValidated{}, fmt.Errorf("预占期限不能晚于开始")
		}
		holdCanonical = hold.canonical
	} else if record["holdUntil"] != nil {
		return intakeValidated{}, fmt.Errorf("非待确认状态不能携带预占期限")
	}
	active := status == "pending_confirmation" || status == "confirmed" || status == "in_use"
	if active {
		if record["releasedAt"] != nil || record["releaseReason"] != nil {
			return intakeValidated{}, fmt.Errorf("有效占用不能携带释放事实")
		}
	} else {
		released, err := parseUTC(record["releasedAt"])
		if err != nil {
			return intakeValidated{}, err
		}
		relReason, ok := record["releaseReason"].(string)
		if !ok || strings.TrimSpace(relReason) == "" || len(relReason) > 512 {
			return intakeValidated{}, fmt.Errorf("终态快照缺少释放原因")
		}
		if status == "pending_expired" && released.canonical < holdCanonical {
			return intakeValidated{}, fmt.Errorf("过期释放早于预占期限")
		}
		if (status == "completed" || status == "no_show") && released.canonical < start.canonical {
			return intakeValidated{}, fmt.Errorf("历史释放早于预约开始")
		}
	}
	return intakeValidated{
		status:          status,
		allocRev:        allocRev,
		durationMinutes: durMin,
		isPeakWindow:    start.hour >= 12 && start.hour < 22,
		eventSequence:   evtSeq,
		eventType:       evtType,
		actorSubject:    actor,
		reason:          reasonText,
	}, nil
}
