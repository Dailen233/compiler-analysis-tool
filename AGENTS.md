# AGENTS.md — Compiler Analysis Tool 开发协作规范

本文件定义了本仓库的工程开发规范，所有开发者与 AI 辅助工具在本项目工作时必须严格遵守。

## 1. 语言与文档规范

- 交流、任务规划、设计文档、提交说明中的中文描述与验收报告统一使用**简体中文**。
- 技术术语、代码标识符、API 路径、命令与标准协议名称保留英文（如 `LL(1)`、`FIRSTVT`、`LR(0)`、`net/http`、`gofmt`）。
- 所有技术文档必须与当前代码实现保持一致，禁止编写与实现脱节的虚构接口或未落地功能。

## 2. 编码规范

### 2.1 Go 后端规范

- 优先使用 Go 标准库（如 `net/http`、`encoding/json`、`testing`），不引入 Gin 等非必要第三方框架。
- 目录遵循标准工程分层：
  - `backend/cmd/server`：程序入口与进程生命周期管理。
  - `backend/internal/grammar`：公共文法数据结构、解析器、分词器、规模保护与分析轨迹模型。
  - `backend/internal/analysis`：LL(1)、算符优先、LR(0) 与文法变换核心算法（纯逻辑，零 HTTP 依赖）。
  - `backend/internal/api`：HTTP 路由、请求解码、参数校验与 JSON 响应协议。
- 所有 Go 代码必须通过 `gofmt` 格式化与 `go vet ./...` 静态检查。
- 明确处理错误与边界条件，禁止吞掉错误或用 `panic` 掩盖非法输入。
- 面向前端的 JSON 切片字段尽量初始化为空切片 `[]T{}`，避免意外序列化为 `null`。

### 2.2 Vue 前端规范（后续阶段适用）

- 使用 Vue 3 + TypeScript + Vite，优先采用 Composition API（`<script setup lang="ts">`）。
- 沿用项目已有包管理器，不擅自替换构建工具或核心框架。
- 前端与后端交互严格遵循 `docs/architecture.md` 中的 API 契约。

## 3. 分支与提交规范

- `main`：主分支，仅接受经过完整测试与审查的合并，**禁止直接向 `main` 推送或强推**。
- `ai-baseline`：保存初始 AI 生成的后端基线快照（`c20dda745a40e4e7e734343ef1529e98a7dfdf7d`），**禁止修改、rebase 或重写其历史**。
- 功能与重构开发必须在独立分支进行（如 `feat/backend-foundation`、`feat/frontend-ui`、`fix/...`）。
- 提交信息遵循 Conventional Commits（如 `refactor(backend): ...`、`fix(analysis): ...`、`docs: ...`、`test(analysis): ...`）。
- 结构重构与缺陷修复必须拆分提交，便于独立审查与回溯。

## 4. 测试与验收要求

每次提交前至少执行并通过：

- `gofmt -l backend/`（输出为空）
- `cd backend && go build ./...`
- `cd backend && go test -v -count=1 ./...`
- `cd backend && go vet ./...`
- `cd backend && go test -race ./...`
- `cd backend && go test -cover ./...`
- `git diff --check`

**严禁伪造、猜测或补写未实际执行的测试结果**；所有测试结论必须来自当前工作树的真实运行输出。

## 5. AI Baseline 与开发证据保留规则

- 完整保留 `ai-baseline` 分支作为初始 AI 代码对照。
- 发现算法或工程缺陷时，应先记录原始现象与最小复现用例，运行并保留修复前失败日志，再实施修复并保留修复后通过日志。
- 真实运行日志、完整对话记录、未脱敏截图等私有证据保存在 `.gitignore` 忽略的 `private/` 目录中。

## 6. 隐私与公开仓库安全红线

- **严禁**将个人隐私信息（姓名、学号、联系方式）、学校内部资料、课程内部文档、密钥/令牌或完整私人对话提交至公开仓库。
- 每次推送前必须检查 `git status` 与 `git diff`，确认无敏感信息泄露。
