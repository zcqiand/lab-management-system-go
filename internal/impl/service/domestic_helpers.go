package service

import (
	"encoding/json"
	"time"
)

// domestic_helpers.go — B3 服务（receipts/sample/summary/report_flow）共享支撑件
// （REQ-2026-044 批② ADR-0061：M06/M04 域服务退役时，其包内共享 helper 迁入 B3
// 保留面——计划 Step 1「被引用的读路径函数保留或迁入 B3 服务文件」）。
//
// NowISO 自 catalog_service.go 迁入；jsonbMap 自 parameter_plane_service.go 迁入。

// NowISO 应用层时间戳（lab 家族 created_at/updated_at 是 TEXT 列，ISO-8601 UTC
// 串由应用层维护——rails ApplicationRecord.now_iso / springboot nowIso() 镜像）。
func NowISO() string {
	return time.Now().UTC().Format("2006-01-02T15:04:05+00:00")
}

// jsonbMap jsonb 列回读为对象（nil/空 → {}）。
func jsonbMap(v any) map[string]any {
	out := map[string]any{}
	switch raw := v.(type) {
	case []byte:
		_ = json.Unmarshal(raw, &out)
	case string:
		_ = json.Unmarshal([]byte(raw), &out)
	}
	return out
}
