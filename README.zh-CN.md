# 建筑工程实验室管理系统 Go 端

[English](README.md) | 简体中文 | [繁體中文](README.zh-TW.md) | [日本語](README.ja.md)

建筑工程实验室管理系统 Go 端（`lab-management-system-go`）——一句话系统定位（待补）。

本仓为《（书稿信息待补）》案例（待补）的可运行配套工程，是书稿代码块的 **source of truth**。

## 快速开始

```bash
# 前置：go 1.25+ 在 PATH（本机 scoop 装 1.27.3，GOPROXY=goproxy.cn）
go test ./...                          # 全量测试（零三方依赖，无 Key / 无 Docker / 无网可跑）
SERVER_PORT=5211 go run ./cmd/server   # 本地起服务（缺 SERVER_PORT 会 fail-fast 退出）
curl http://127.0.0.1:5211/health      # 探活：{"mode":"go","ok":true}
go build -o server.exe ./cmd/server    # 生产构建
```

门禁在 suite 根目录跑：`python scripts/gate.py -p lab-management-system-go`（L0-L5）。

## 功能特性

按特性分点描述核心功能（见 `docs/functions/function-tree.md`）。

已交付基础设施：`GET /health` 家族统一探活端点 + `SERVER_PORT` fail-fast 端口装配（REQ-2026-001，基础设施端点不进功能树）。

## 技术栈

| 技术 | 版本 |
| :--- | :--- |
| Go | 1.25+（go.mod 指令版；工具链 1.27.3） |
| 依赖 | 零三方依赖——四门（gofmt/vet/build/test）全走工具链自带命令 |

> 依赖版本与 `version-lock.json` 的 `version_lock` 一致，不引入 lock 外的库。

## 配套书籍及章节映射

| 章 | 主题 | 对应源文件 |
| :--- | :--- | :--- |
| （待补） | | |

### 书一《Go 从入门到实践》（卷一—卷二—卷三—卷四—卷五）

- 书稿定位：xr-know-029，第 1、2、3、4、5、6、7、8、9、11、14、15、20、22、23、25、26、27、28、31、32、33、34、36、37、38 章正文代码块挂本仓 `source=` 锚点
- 配套版本：`v0.2.6-20261210`（registry 冻结 tag，代码以此为准）

| 章 | 章题 | 对应源文件 |
| :--- | :--- | :--- |
| 1 | 开发环境与工程基座 | `internal/impl/api/inspection_catalog_impl.go` + `internal/impl/service/catalog_service.go` |
| 2 | 类型系统与结构体建模 | `internal/impl/api/inspection_catalog_impl.go` + `internal/impl/service/catalog_service.go` |
| 3 | 错误处理与错误值设计 | `internal/impl/api/business_plane_impl.go` + `internal/impl/service/business_plane_service.go` |
| 4 | 接口与组合 | `internal/impl/api/inspection_catalog_impl.go` + `internal/impl/api/inspection_dictionary_impl.go` + `internal/impl/service/catalog_service.go` + `internal/impl/service/inspection_dictionary_service.go` |
| 5 | goroutine 与 channel：并发基座 | `internal/impl/api/receipts_impl.go` + `internal/impl/service/summary_service.go` |
| 6 | 泛型与现代 Go 口径 | `internal/impl/api/business_plane_impl.go` + `internal/impl/api/inspection_catalog_impl.go` + `internal/impl/service/business_plane_service.go` + `internal/impl/service/catalog_service.go` |
| 7 | 测试基座 go test | `internal/impl/api/inspection_catalog_impl.go` + `internal/impl/api/samples_impl.go` + `internal/impl/service/catalog_service.go` + `internal/impl/service/sample_plane_service.go` |
| 8 | 第一个 Go HTTP 服务 | `internal/impl/api/inspection_catalog_impl.go` + `internal/impl/service/catalog_service.go` |
| 9 | 契约先行与 oapi-codegen | `internal/impl/api/business_plane_impl.go` + `internal/impl/service/business_plane_service.go` |
| 11 | GORM 入门与数据访问 | `internal/impl/api/inspection_catalog_impl.go` + `internal/impl/service/catalog_service.go` |
| 14 | 密码登录与 bcrypt | `internal/impl/api/auth_impl.go` + `internal/impl/service/auth_service.go` |
| 15 | 依赖注入思想 Go 式 | `internal/impl/api/auth_impl.go` + `internal/impl/service/auth_service.go` |
| 20 | 缓存层设计 | `internal/impl/api/auth_impl.go` + `internal/impl/saas/menu_mapper.go` + `internal/impl/service/auth_service.go` |
| 22 | 数据层测试策略 | `internal/impl/api/samples_impl.go` + `internal/impl/service/sample_plane_service.go` |
| 23 | 配置管理与环境治理 | — |
| 25 | 契约治理与 OpenAPI 治理 | `internal/impl/api/business_plane_impl.go` + `internal/impl/service/business_plane_service.go` |
| 26 | 容器化 Docker 与静态二进制 | — |
| 27 | CI/CD 流水线 | — |
| 28 | 部署拓扑与进程模型 | — |
| 31 | SSO 单点登录（双项目集成） | `internal/impl/api/auth_impl.go` + `internal/impl/auth/directory.go` + `internal/impl/saas/idp_client.go` + `internal/impl/service/auth_service.go` |
| 32 | OAuth2 客户端与令牌治理 | `internal/impl/api/auth_impl.go` + `internal/impl/service/auth_service.go` |
| 33 | WebSocket 实时通信 | `internal/impl/api/receipts_impl.go` + `internal/impl/service/receipts_service.go` + `internal/impl/service/report_flow_service.go` |
| 34 | 后台任务与消息队列深化 | `internal/impl/api/receipts_impl.go` + `internal/impl/service/receipts_service.go` + `internal/impl/service/report_flow_service.go` |
| 36 | 全文搜索 | `internal/impl/api/business_plane_impl.go` + `internal/impl/api/receipts_impl.go` + `internal/impl/api/samples_impl.go` + `internal/impl/service/business_plane_service.go` + `internal/impl/service/receipts_service.go` + `internal/impl/service/sample_plane_service.go` |
| 37 | 高可用与故障演练 | — |
| 38 | 收官复盘与能力地图 | — |
## 快速链接

- [CLAUDE.md](CLAUDE.md) — 开发约定与编码规范
- [系统架构.md](docs/ARCHITECTURE.md) — 结构 / 边界 / 数据流 / 决策
- [功能规格.md](docs/functions/function-tree.md) — 功能名称、描述与验收标准
- [未来开发计划](PLAN.md) — 待办与迭代方向
- [更新日志](CHANGELOG.md) — 版本变更记录
