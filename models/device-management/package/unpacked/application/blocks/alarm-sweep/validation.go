package block

import (
	"fmt"
	"strings"
)

func parseSweepSeverity(raw any) string {
	params, ok := raw.(map[string]any)
	if !ok || params["severity"] == nil {
		return ""
	}
	s := strings.TrimSpace(fmt.Sprint(params["severity"]))
	switch s {
	case "critical", "major", "minor":
		return s
	default:
		return ""
	}
}
