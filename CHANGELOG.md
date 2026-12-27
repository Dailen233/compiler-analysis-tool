# Changelog

All notable changes to **Compiler Analysis Tool** are documented in this file.

## [1.0.1] - 2026-12-27

### Fixed
- **DEF-05（正式版增量修复）**：LL(1)、算符优先、LR(0) 循环达到步数上限后，在写入终止快照前统一调用 `CheckLimits`，避免最终快照突破分析栈深度及累计轨迹符号预算。原修复提交 `4759f52`，由学生在 AI 辅助下于本机修改、回归验证并推送。
- 新增 `TestStudentTerminalSnapshotLimits`，覆盖三类分析器的终止快照、栈深度和 `inconclusive` 语义。

### Documentation
- 标注 DEF-01、DEF-02、DEF-04 的历史修复位置与 DEF-05 的新修复位置；新增 [基线复现实验与正式版修复说明](docs/student-review.md)，区分 AI 辅助开发的历史修复与后续本机复现实验。

## [1.0.0-rc.1] - 2026-12-23

### Added
- **B6 发布候选与独立运行**：
  - 基于 Go `embed`（`-tags embed_web`）实现零外部依赖的单二进制同源服务，普通 `go test ./...` 保持零前端产物依赖。
  - 新增一键开发启动脚本 `scripts/dev.sh`、Linux + Windows amd64 跨平台发布打包脚本 `scripts/build-release.sh`、非 root 多阶段 `Dockerfile` 与手动/Tag 触发的 `.github/workflows/release-build.yml`。
  - 新增课堂演示模式（一键放大字号与表格密度，可选浏览器全屏）、自适应短表空间分配与 `localStorage` 面板尺寸持久化。
  - 将 Chrome CDP 多分辨率端到端浏览器验收沉淀至仓库内 `tests/e2e/browser_acceptance.mjs`。
- **B5 交互式可视化与 IDE 工作台升级**：
  - 后端新增可选 `trace.steps[].meta`（`StepMeta`）结构化联动元数据与 `errorCode` / 1-based `errorLine` 错误定位字段（OpenAPI `v0.4.0`）。
  - 自研纯 TypeScript 分层布局与 SVG LR(0) 自动机拓扑图（自环、同层防穿模外绕弧线、平行边、指针缩放平移、节点/项目集/表联动、大规模降级保护）。
  - 实现 LL(1)、算符优先与 LR(0) 三类算法的完整逐步回放演示、分析栈/句柄可视化及深度数据联动。
  - 新增 CodeMirror 6 CFG 语法高亮、真实行诊断高亮、文法符号索引、Markdown 报告复制与 JSON 导出。
- **B3/B4 API 契约、CI 与前端工作台**：
  - 新增 `docs/api/openapi.yaml`、GitHub Actions 前后端 CI 工作流与 Vue 3 + TypeScript + Vite 工作台。
- **B1/B2 后端工程化重构与算法加固**：
  - 将后端重构为 `cmd/server`、`internal/grammar`、`internal/analysis`、`internal/api` 分层架构，零第三方 Go 依赖。
  - 引入 `trace.status` 三态语义（`accepted` / `rejected` / `inconclusive`）、无左递归短路优化、展开与轨迹资源保护及有界语言枚举测试。

### Fixed
- 修复前端异步请求在途修改输入或切换算法时旧错误响应污染当前诊断的状态竞态问题，以及慢健康检查覆盖在线状态的竞态问题。
- 修复全局 `Space` / 方向键快捷键在按钮或帮助弹窗获得焦点时的误拦截问题。
- 修复 Markdown 表格导出未转义 `|` 符号及剪贴板复制失败静默无反馈的问题。
- 迁移弃用图标包 `lucide-vue-next` 至官方维护包 `@lucide/vue`，升级 `vitest` 5、`jsdom` 31、`vue-tsc` 3.4，消除全部 Critical/High 开发依赖安全漏洞与弃用告警。
- 修复 B1—B3 审计发现的纯左递归 LL(1) 误判、自环产生式静默丢失、展开组合爆炸、空终结符误切分、终止快照超限越界等问题。
