package api

import (
	"net/http"
)

// gen_stubs_impl.go — 契约镜像同步批（shared 8546aa6..4d42191 随批）生成面补齐：
// regen 后 ServerInterface 新增 print 渲染三件，域实现未落地，按仓内壳阶段惯例
// notImplemented 占位满足接口。后续切片落地时逐一替换本文件对应方法。
//
// REQ-2026-044 批②（ADR-0061 2026-12-13 人裁）：M06/M04 摘面——calc ×2 与
// report-name-interfaces ×8 域 op 随 shared 契约摘除，本壳收缩为 print ×3。

// print 域（lab-print 消费面：模板清单 / schema / 渲染）。

func (s *Server) PrintRenderPrint(w http.ResponseWriter, r *http.Request) {
	notImplemented(w)
}

func (s *Server) PrintListPrintTemplates(w http.ResponseWriter, r *http.Request) {
	notImplemented(w)
}

func (s *Server) PrintGetPrintTemplateSchema(w http.ResponseWriter, r *http.Request, code string) {
	notImplemented(w)
}
