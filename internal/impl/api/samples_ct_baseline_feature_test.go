package api

// samples_ct_baseline_feature_test.go — CT 基准对齐 red-first（REQ-2026-046 双闸解堵）。
//
// CT samples-write M96.F02.I03 打的 payload 是 {receiptId, name, spec}（无
// sampleCode，探「接样单不存在 400/404 也是契约面」）；当前实现 sampleCode 空
// 串直插 → 唯一索引 idx_samples_tenant_code 二次撞 / 契约必填缺校验，CI 实得
// 500。nextjs oracle 与 fastapi 对缺必填统一 400（RequestValidationError 收口），
// 本仓对齐：sampleCode 必填 → 400 BAD_REQUEST。
//
// fn: M96.F02.I03

import (
	"net/http"
	"testing"
)

func TestSampleCreateBlankSampleCodeIs400(t *testing.T) {
	s := dictServer(t)
	hdr := dictHdr(t)
	suffix := t.Name()
	receiptID := seedReceipt(t, s, hdr, suffix)

	// CT 同形 payload：无 sampleCode（只带 name/spec 两个 CT 探针键）
	rec := doJSON(t, s, "POST", "/api/samples",
		map[string]any{"receiptId": receiptID, "name": "ct-smp-" + suffix, "spec": "10x10x10mm"}, hdr)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("缺 sampleCode（CT 同形 payload）应 400，得 %d: %s", rec.Code, rec.Body.String())
	}
}
