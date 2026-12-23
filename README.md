# Compiler Analysis Tool

面向编译原理学习与教学的语法分析组合分析工具，提供上下文无关文法解析、文法改写及三类经典语法分析算法的可解释执行引擎。

## 核心功能

- **文法解析与校验**：支持 `->` / `→`、`|` 多候选、`ε` 空产生式、空格分词与单字符终结符紧凑输入。
- **LL(1) 分析**：计算 `FIRST`、`FOLLOW`、`SELECT` 集，构建预测分析表（完整保留冲突候选），检测左递归并输出逐步分析轨迹。
- **文法变换**：
  - 左递归检测（含可空前缀可达性）与标准有序左递归消除（含展开规模保护与自环记录）。
  - 多级最长公共前缀左公因子提取。
- **算符优先分析**：校验算符文法（拒绝空产生式与相邻非终结符），计算 `FIRSTVT`、`LASTVT` 与优先关系表，执行最左素短语句柄归约分析。
- **LR(0) 分析**：构造增广文法、项目集规范族（CLOSURE/GOTO 与状态去重）、`ACTION/GOTO` 表（保留移进/归约及归约/归约冲突）与移进-归约分析轨迹。
- **JSON HTTP API**：基于 Go 标准库 `net/http` 提供 `/api/health` 与 `/api/analyze`。

## 技术栈

- **Backend**：Go（纯标准库，无第三方依赖）
- **Frontend**：Vue 3 + TypeScript + Vite（规划中，下一阶段实现）
- **Testing**：Go `testing`、`net/http/httptest`、`-race` 与覆盖率报告

## 项目结构

```text
compiler-analysis-tool/
├── AGENTS.md                   # 开发与 AI 协作规范
├── README.md                   # 项目说明
├── backend/                    # Go 后端服务与核心算法
│   ├── go.mod
│   ├── cmd/server/             # HTTP 服务入口与优雅退出
│   └── internal/
│       ├── grammar/            # 文法模型、解析、分词、规模保护与 Trace
│       ├── analysis/           # LL(1)、算符优先、LR(0) 与文法变换算法
│       └── api/                # HTTP 路由、请求校验与 JSON 协议
├── docs/                       # 需求、架构、基线与验证文档
├── frontend/                   # Vue 3 前端目录（下一阶段建设）
└── tests/                      # 集成测试预留目录
```

## 快速开始

### 启动后端服务

```bash
cd backend
go run ./cmd/server
```

默认监听 `127.0.0.1:8081`，可通过环境变量 `COMPILER_ADDR` 自定义监听地址。

### 调用示例

```bash
# 健康检查
curl -sS http://127.0.0.1:8081/api/health

# LR(0) 语法分析
curl -sS -X POST http://127.0.0.1:8081/api/analyze \
  -H 'Content-Type: application/json' \
  -d '{"grammar":"S -> C C\nC -> c C | d","input":"c d d","method":"lr0"}'
```

`method` 可选值：`ll1`、`operator`、`lr0`、`left-recursion`、`factor`。

### 运行测试与检查

```bash
cd backend
go build ./...
go test -v -count=1 ./...
go vet ./...
go test -race -cover ./...
```

## 相关文档

- [需求规格说明](docs/requirements.md)
- [后端架构与 API 设计](docs/architecture.md)
- [AI Baseline 记录](docs/backend-baseline.md)
- [算法审计与验证报告](docs/validation.md)

## License

MIT
