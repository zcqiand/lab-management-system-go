package api

import (
	"net/http"

	genapi "lab-management-system-go/internal/gen/api"
)

// gen_stubs_impl.go — 契约镜像同步批（shared 8546aa6..4d42191 随批）生成面补齐：
// regen 后 ServerInterface 新增 13 op（calc evaluate/record、print 渲染三件、
// report-name-interfaces 八件），域实现未落地，按仓内壳阶段惯例 notImplemented
// 占位满足接口。后续切片落地时逐一替换本文件对应方法。

// calc 域（ REQ-2026-043 同族：求值引擎 + 评测记录查询）。

func (s *Server) CalcEvaluateCalc(w http.ResponseWriter, r *http.Request) {
	notImplemented(w)
}

func (s *Server) CalcGetCalcRecord(w http.ResponseWriter, r *http.Request, recordId string) {
	notImplemented(w)
}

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

// report-name-interfaces 域（报告名称接口 CRUD + 链接管理八件）。

func (s *Server) ReportNameInterfacesListReportNameInterfaces(w http.ResponseWriter, r *http.Request, params genapi.ReportNameInterfacesListReportNameInterfacesParams) {
	notImplemented(w)
}

func (s *Server) ReportNameInterfacesCreateReportNameInterface(w http.ResponseWriter, r *http.Request) {
	notImplemented(w)
}

func (s *Server) ReportNameInterfacesUnlinkReportNameInterface(w http.ResponseWriter, r *http.Request) {
	notImplemented(w)
}

func (s *Server) ReportNameInterfacesListReportNameInterfaceLinks(w http.ResponseWriter, r *http.Request, params genapi.ReportNameInterfacesListReportNameInterfaceLinksParams) {
	notImplemented(w)
}

func (s *Server) ReportNameInterfacesLinkReportNameInterface(w http.ResponseWriter, r *http.Request) {
	notImplemented(w)
}

func (s *Server) ReportNameInterfacesDeleteReportNameInterface(w http.ResponseWriter, r *http.Request, code string) {
	notImplemented(w)
}

func (s *Server) ReportNameInterfacesGetReportNameInterface(w http.ResponseWriter, r *http.Request, code string) {
	notImplemented(w)
}

func (s *Server) ReportNameInterfacesUpdateReportNameInterface(w http.ResponseWriter, r *http.Request, code string) {
	notImplemented(w)
}
