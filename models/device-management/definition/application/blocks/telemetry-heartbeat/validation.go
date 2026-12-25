package block

import (
	"fmt"
	"strings"
)

func validateHeartbeatRecord(record map[string]any) error {
	if record == nil {
		return fmt.Errorf("缺少遥测采集记录")
	}
	if record["device"] == nil {
		return fmt.Errorf("遥测心跳缺少设备引用")
	}
	sampledAt, _ := record["sampledAt"].(string)
	if strings.TrimSpace(sampledAt) == "" {
		return fmt.Errorf("遥测心跳缺少采样时间")
	}
	return nil
}
