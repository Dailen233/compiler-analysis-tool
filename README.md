# Compiler Analysis Tool

面向编译原理学习与教学的语法分析组合分析工作台，提供上下文无关文法解析、文法改写、三类经典语法分析算法引擎与桌面优先的 Web 交互式工作台。

## 核心功能

- **文法解析与校验**：支持 `->` / `→`、`|` 多候选、`ε` 空产生式、空格分词、单字符终结符紧凑输入与纯文本文件导入（`.txt` / `.cfg` / `.grammar` / `.bnf`）。
- **LL(1) 预测分析**：计算 `FIRST`、`FOLLOW`、`SELECT` 集与预测分析表（完整保留并高亮冲突候选），检测左递归并输出逐步分析轨迹。
- **算符优先分析**：校验算符文法（拒绝空产生式与相邻非终结符），计算 `FIRSTVT`、`LASTVT` 与优先关系矩阵，执行最左素短语句柄归约。
- **LR(0) 分析**：构造增广文法、项目集规范族（CLOSURE / GOTO 与状态去重）、`ACTION / GOTO` 分组分析表与移进-归约轨迹。
- **文法变换**：
  - 左递归检测（含可空前缀可达性）与标准有序左递归消除（支持无左递归短路、自环记录、展开规模保护）。
  - 多级最长公共前缀左公因子提取，支持一键将改写后的文法载入编辑器继续分析。
- **三态分析结论**：严格区分 `accepted`（接受）、`rejected`（输入语法错误拒绝）与 `inconclusive`（文法冲突或资源超限）。
- **原创桌面工作台（Vue 3 + CodeMirror 6）**：默认浅色主题与可选深色主题、内置多类教学示例、防竞态请求控制与实时后端健康状态监测。

## 技术栈

- **Backend**：Go（纯标准库 `net/http`，零第三方依赖）
- **Frontend**：Vue 3 + TypeScript + Vite + CodeMirror 6 + Lucide
- **CI & Testing**：Go `testing`（`-race` / `-cover`）、Vitest、`vue-tsc`、GitHub Actions

## 项目结构

```text
compiler-analysis-tool/
├── .github/workflows/ci.yml    # GitHub Actions CI（Go + Frontend）
├── AGENTS.md                   # 开发与 AI 协作规范
├── README.md                   # 项目说明与启动指南
├── backend/                    # Go 后端服务与核心算法
│   ├── go.mod
│   ├── cmd/server/             # HTTP 服务入口与优雅退出
│   └── internal/
│       ├── grammar/            # 文法模型、解析、分词、规模保护与 Trace
│       ├── analysis/           # LL(1)、算符优先、LR(0) 与文法变换算法
│       └── api/                # HTTP 路由、请求校验与 JSON 协议
├── frontend/                   # Vue 3 + TypeScript + Vite 工作台
│   ├── package.json
│   ├── vite.config.ts          # /api 代理至 127.0.0.1:8081
│   └── src/
│       ├── api/                # HTTP 客户端封装
│       ├── types/              # OpenAPI 对齐的 TypeScript 类型
│       ├── composables/        # 状态管理、防竞态控制与主题切换
│       ├── examples/           # 内置合法/冲突/非法/变换示例
│       ├── components/         # CodeMirror 6 编辑器、结果表与轨迹面板
│       └── views/              # 主工作台视图
└── docs/                       # 需求、架构、OpenAPI 契约、UI 设计与验证报告
```

## 本地启动指南

### 1. 启动后端服务（终端 1）

```bash
cd backend
go run ./cmd/server
```

默认监听 `http://127.0.0.1:8081`（可通过环境变量 `COMPILER_ADDR` 自定义）。

### 2. 启动前端开发工作台（终端 2）

```bash
cd frontend
npm ci
npm run dev
```

前端默认运行在 `http://127.0.0.1:5173`，通过 Vite proxy 自动将 `/api/*` 请求代理至 `http://127.0.0.1:8081`（可通过 `VITE_API_TARGET` 环境变量修改代理目标）。

### 3. 运行全量测试与构建

```bash
# 后端检查与测试
cd backend
go build ./...
go vet ./...
go test -v -race -cover -count=1 ./...

# 前端检查、测试与构建
cd frontend
npm ci
npm run type-check
npm run test
npm run build
```

## 相关文档

- [需求规格说明](docs/requirements.md)
- [后端架构与 API 设计](docs/architecture.md)
- [OpenAPI 3.0 接口契约](docs/api/openapi.yaml)
- [前端 UI 调研与原创设计方案](docs/ui-design.md)
- [AI Baseline 记录](docs/backend-baseline.md)
- [算法审计与验证报告](docs/validation.md)

## License

MIT
