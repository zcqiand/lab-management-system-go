package api

// feature_helpers_test.go — Feature 测试共享助手（域 Feature 测试共用，Task 5 起）。

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"lab-management-system-go/internal/impl/auth"
	"lab-management-system-go/internal/testsupport"
)

// doJSON 结构体 body 助手（marshal 后走 doReq 同一条生成路由分发）。
func doJSON(t *testing.T, s *Server, method, target string, body any, headers map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	var reader io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("body marshal: %v", err)
		}
		reader = bytes.NewReader(raw)
	} else {
		reader = strings.NewReader("")
	}
	req := httptest.NewRequest(method, target, reader)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	newMux(s).ServeHTTP(rec, req)
	return rec
}

var _ = http.MethodGet

// seedReportNameRow raw SQL 直插 inspection_report_names 父行（REQ-2026-044 批②
// ADR-0061：report-names API 面随摘面退役，receipts_category_fk / summary 窄读
// 父表仍在库——fastapi/laravel 批②同款形状）。
func seedReportNameRow(t *testing.T, s *Server, code, name, summaryName string) {
	t.Helper()
	now := time.Now().UTC().Format("2006-01-02T15:04:05+00:00")
	if err := s.DB.Exec(
		`INSERT INTO inspection_report_names (code, name, summary_name, sort_order, created_at, updated_at)
		 VALUES (?, ?, ?, 0, ?, ?) ON CONFLICT (code) DO NOTHING`,
		code, name, summaryName, now, now).Error; err != nil {
		t.Fatalf("seed inspection_report_names: %v", err)
	}
}

// jsonArr 裸数组响应解析（list 无信封端点）。REQ-2026-044 批②：parameter_plane
// Feature 测试退役时迁入本文件。
func jsonArr(t *testing.T, rec *httptest.ResponseRecorder) []any {
	t.Helper()
	var arr []any
	if err := json.Unmarshal(rec.Body.Bytes(), &arr); err != nil {
		t.Fatalf("响应非数组: %v: %s", err, rec.Body.String())
	}
	return arr
}

// catalogToken 用测签发 TENANT-001 会话 token（Bearer 保护端点通用；REQ-2026-044
// 批②：catalog Feature 测试退役时迁入本文件）。
func catalogToken(t *testing.T, tenantID string) string {
	t.Helper()
	tok, err := auth.TokenService{}.IssueAccess("tester", tenantID)
	if err != nil {
		t.Fatalf("签发测试 token 失败: %v", err)
	}
	return tok
}

// dictServer 每用例一条事务贯穿（复用 catalog 的 env 签发链）。REQ-2026-044 批②
// （ADR-0061）：M06/M04 域 Feature 测试退役时共享 helper 迁入本文件——字典测试
// 起源，receipts 等 B3 Feature 测试继续使用。
func dictServer(t *testing.T) *Server {
	t.Helper()
	setHandlerEnv(t)
	return &Server{DB: testsupport.Tx(t)}
}

// dictHdr Bearer 头（JwtGuard 保护端点通用）。
func dictHdr(t *testing.T) map[string]string {
	return map[string]string{"Authorization": "Bearer " + catalogToken(t, "TENANT-001")}
}
