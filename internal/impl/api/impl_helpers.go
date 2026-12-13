package api

// impl_helpers.go — api 包共享 helper（REQ-2026-044 批② ADR-0061：M06/M04 域
// impl 退役时包内共享 helper 迁入 B3 保留面——计划 Step 1「被引用的读路径函数
// 保留或迁入 B3 服务文件」）。
//
// decodeBodyInto/enumStr 自 inspection_dictionary_impl.go 迁入；
// derefStr 自 inspection_catalog_impl.go 迁入。strPtrVal/f64FromF32 仅退役域
// 使用，随域删除不迁移。

import (
	"encoding/json"
	"net/http"
)

// decodeBodyInto 解析请求体（解析失败 → 零值结构，rails rescue {} 语义）。
func decodeBodyInto(r *http.Request, v any) {
	_ = json.NewDecoder(r.Body).Decode(v)
}

// enumStr 泛化枚举指针解引（nil → 空串；sourceType/status/role 复用）。
func enumStr[T ~string](v *T) string {
	if v == nil {
		return ""
	}
	return string(*v)
}

// derefStr 指针解引（nil → 空串）。
func derefStr(v *string) string {
	if v == nil {
		return ""
	}
	return *v
}
