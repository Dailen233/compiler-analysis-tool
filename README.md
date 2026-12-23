# Compiler Analysis Tool

> 面向编译原理学习、教学与实验的桌面优先交互式语法分析组合工作台。
>
> *An interactive desktop-first parser workbench for Compiler Principles education — supporting LL(1), Operator Precedence, LR(0) automaton visualization, step-by-step trace playback, and grammar transformations, packaged as a zero-dependency standalone Go binary.*

![LL(1) 预测分析与逐步回放工作台](docs/assets/workbench-ll1-light.png)

## 核心功能

- **上下文无关文法编辑器（CodeMirror 6）**：支持 `->` / `→`、`|` 多候选与 `ε` 空产生式；内置实时 CFG 语法高亮、1-based 精确错误行诊断高亮、文法符号索引快速定位、`Ctrl/Cmd + Enter` 一键运行及纯文本文件导入（`.txt` / `.cfg` / `.grammar` / `.bnf`）。
- **LL(1) 预测分析**：自动计算 `FIRST`、`FOLLOW`、`SELECT` 集与预测分析表 `M[A, a]`，完整保留并高亮冲突候选，检测无出口纯左递归；回放时同步高亮查表单元格、产生式与编辑器对应行。
- **算符优先分析**：校验算符文法合法性（拦截空产生式与相邻非终结符），计算 `FIRSTVT`、`LASTVT` 与算符优先关系矩阵（`<` / `=` / `>`），回放时可视化标识待归约的最左素短语句柄及矩阵比较位置。
- **LR(0) 自动机拓扑图与分析**：构造增广文法、项目集规范族、`ACTION / GOTO` 合并分析表与状态转换明细表；内置交互式 SVG 状态机拓扑图（区分初始态、接受态、当前态、目标态与冲突态，支持自环、同层防穿模弧线、平行边、指针缩放平移、节点/项目集/表行双向联动及大规模状态表格降级保护）。
- **文法变换**：
  - **左递归消除**：检测直接/间接及可空前缀左递归，无左递归直接短路返回，内置自环记录与展开组合爆炸上限保护。
  - **左公因子提取**：迭代提取多级最长公共左前缀并保留空后缀，支持一键将改写后的文法载入编辑器继续执行 LL(1) 分析。
- **交互式轨迹回放与三态语义**：严格区分 `accepted`（接受）、`rejected`（输入非法拒绝）与 `inconclusive`（文法冲突或资源超限）；支持首步/上一步/播放暂停/下一步/末步、4 档调速、进度滑块、键盘快捷键与执行动作前快照可视化。
- **教学与交付体验**：默认浅色 + 低饱和深色主题、可拖动/折叠与持久化布局、一键**课堂演示模式**（投影大字号优化）、Markdown 报告复制与 JSON 导出、单二进制同源生产发布。

<table>
  <tr>
    <td><img src="docs/assets/workbench-lr0-automaton.png" alt="LR(0) 自动机拓扑图与状态检查器" /></td>
    <td><img src="docs/assets/workbench-dark-theme.png" alt="深色主题下的 LR(0) 交互回放" /></td>
  </tr>
</table>

## 快速上手

请根据你的使用方式选择对应入口：

### 方式一：下载已构建的独立可执行程序（零环境依赖，无需安装 Go 或 Node.js）

如果你直接获取了发布包（或从 GitHub Actions Artifacts / 正式 Release 下载了单文件程序），**无需安装 Go、Node.js 或任何运行库**：

- **Linux (`amd64`)**：
  ```bash
  chmod +x compiler-analysis-tool-linux-amd64
  ./compiler-analysis-tool-linux-amd64
  ```
- **Windows (`amd64`)**：
  双击 `compiler-analysis-tool-windows-amd64.exe`，或在 PowerShell / 终端中运行：
  ```powershell
  .\compiler-analysis-tool-windows-amd64.exe
  ```
- **访问与自定义端口**：
  默认监听 **`http://127.0.0.1:8081`**；如需更改端口（例如 `9090`），Linux 下执行 `COMPILER_ADDR=127.0.0.1:9090 ./compiler-analysis-tool-linux-amd64`，Windows PowerShell 下执行 `$env:COMPILER_ADDR="127.0.0.1:9090"; .\compiler-analysis-tool-windows-amd64.exe`。

> **提示**：GitHub Actions 的 `Artifacts`（构建产物压缩包）供开发与 CI 阶段验证，需登录 GitHub 下载且有保留期限；面向最终用户的长期公开下载入口为正式打标签后的 GitHub `Releases` 页面附件。

### 方式二：从源码一键构建独立程序（需要 Go 1.22+、Node.js 22+、npm 10+）

```bash
./scripts/build-release.sh
./dist/release/compiler-analysis-tool-linux-amd64
```

脚本会自动编译前端静态资源并嵌入 Go 单文件程序，同时在 `dist/release/` 生成 Linux amd64、Windows amd64 可执行文件及 `SHA256SUMS.txt`。

### 方式三：本地前后端分离开发模式（需要 Go 1.22+、Node.js 22+、npm 10+）

```bash
# 一键启动（首次克隆缺少 node_modules 时会自动执行 npm ci）
./scripts/dev.sh
```

启动后访问前端 **`http://127.0.0.1:5173`**（自动代理 `/api` 至后端 `127.0.0.1:8081`），按 `Ctrl+C` 一键退出双进程。也可分终端手动启动：

```bash
# 终端 1：后端 API 服务
cd backend && go run ./cmd/server

# 终端 2：前端开发服务（自动代理 /api -> 127.0.0.1:8081）
cd frontend && npm ci && npm run dev
```

### 方式四：Docker 容器运行（可选，多阶段非 root 静态镜像）

```bash
docker build -t compiler-analysis-tool:rc1 .
docker run --rm -p 127.0.0.1:8081:8081 --memory=256m --cpus=1 --read-only compiler-analysis-tool:rc1
```

## 文法书写规范

- 每行一个非终结符的产生式，使用 `->` 或 `→` 分隔左右部，右部候选以 `|` 分隔。
- 符号之间以**空格**分隔（如 `E -> E + T | T`）；第一条产生式左部为开始符号，出现在左部的符号自动识别为非终结符。
- 空产生式右部使用单个 `ε` 表示；`#` 为系统保留结束标记，不可写入文法，也无需在待分析串末尾手动追加。
- 待分析符号串默认以空格分隔终结符（如 `id + id * id`）；当全部终结符均为单字符时允许紧凑输入（如 `cdd`）。

### 典型教学示例

| 算法 | 文法示例 | 测试输入 | 预期结论 |
|---|---|---|---|
| LL(1) | `E -> T E'` / `E' -> + T E' \| ε` / `T -> F T'` / `T' -> * F T' \| ε` / `F -> ( E ) \| id` | `id + id * id` | `accepted`（17 步） |
| LL(1) 冲突 | `S -> i E t S S' \| a` / `S' -> e S \| ε` / `E -> b` | `i b t a e a` | `inconclusive`（`M[S',e]` 冲突） |
| 算符优先 | `E -> E + T \| T` / `T -> T * F \| F` / `F -> ( E ) \| id` | `id + id * id` | `accepted`（11 步句柄归约） |
| LR(0) | `S -> C C` / `C -> c C \| d` | `c d d` | `accepted`（7 状态无冲突） |
| 左递归消除 | `S -> A a \| b` / `A -> A c \| S d \| ε` | — | 消除间接左递归，可继续 LL(1) |

## 项目架构

```text
compiler-analysis-tool/
├── .github/workflows/
│   ├── ci.yml                  # Push/PR 持续集成（Go + Vue）
│   └── release-build.yml       # 手动/Tag 触发的多平台发布构建流
├── backend/                    # 纯 Go 标准库后端（零第三方依赖）
│   ├── cmd/server/             # 服务入口、embed 装配与优雅退出
│   └── internal/
│       ├── grammar/            # 文法解析、ParseError、规模限制、StepMeta 与 Trace
│       ├── analysis/           # LL(1)、算符优先、LR(0)、左递归消除与左公因子提取
│       ├── api/                # HTTP 路由、参数校验、JSON 协议与静态资源同源服务
│       └── webui/              # 构建标签控制的 embed 静态资源适配层
├── frontend/                   # Vue 3 + TypeScript + Vite + CodeMirror 6 + @lucide/vue
│   └── src/                    # api / types / composables / utils / examples / components / views
├── scripts/                    # dev.sh 与 build-release.sh
├── tests/e2e/                  # 仓库内可复现 Chrome CDP 端到端验收脚本
├── docs/                       # 需求矩阵、架构、OpenAPI 0.4.0、UI 设计、验证与 RC 说明
├── Dockerfile                  # 多阶段非 root distroless 生产镜像
└── CHANGELOG.md
```

## 已知算法适用范围

- **LL(1)**：仅对无冲突、无左递归的 LL(1) 文法执行确定性分析；冲突或左递归时保留完整诊断并返回 `inconclusive`。
- **算符优先**：仅适用于无空产生式且无相邻非终结符的算符优先文法；对句柄归约返回匹配的非终结符候选闭包。
- **LR(0)**：严格按 LR(0) 项目集规范族构造，不引入展望符（SLR/LR(1)/LALR 超出当前范围）；存在移进/归约或归约/归约冲突时完整保留冲突表并拒绝确定性分析。
- **文法变换**：标准有序左递归消除不支持需先消空才能暴露的可空前缀左递归（如 `S -> A S a | b; A -> ε`），会明确诊断并提示手工改写；左公因子提取仅处理直接公共左前缀。
- **规模保护**：默认限制 200 条产生式、100 非终结符、150 终结符、单条右部 64 符号、总符号 2000、输入 1000 token、分析 10000 步 / 2000 栈深 / 200000 轨迹符号（超限截断终止快照）。

## 故障排查

- **页面提示「后端离线 / 后端服务不可用」**：开发模式下请确认 Go 后端已在 `127.0.0.1:8081` 启动；如本地配置了 HTTP 代理，访问 `127.0.0.1` 请确保代理绕过本地回环地址（`NO_PROXY=127.0.0.1,localhost`）。
- **端口冲突**：可通过 `COMPILER_ADDR=127.0.0.1:9090` 修改后端端口；开发模式下配合 `VITE_API_TARGET=http://127.0.0.1:9090` 同步代理目标。
- **常规 `go test ./...` 是否需要先编译前端？**：不需要。嵌入式静态资源通过 `-tags embed_web` 隔离，普通 `go test ./...` 零前端产物依赖。

## 测试与贡献

```bash
# 后端全套检查
cd backend && go build ./... && go vet ./... && go test -v -race -cover -count=1 ./...

# 前端全套检查
cd frontend && npm ci && npm run type-check && npm run test && npm run build

# 仓库内可复现 Chrome 端到端验收（需先启动目标服务）
TARGET_URL=http://127.0.0.1:8081/ node tests/e2e/browser_acceptance.mjs
```

详细工程协作规范见 [AGENTS.md](AGENTS.md)，更多设计文档见：
- [需求规格与追踪矩阵](docs/requirements.md)
- [后端架构与 API 设计](docs/architecture.md)
- [OpenAPI 3.0.3 接口契约](docs/api/openapi.yaml)
- [前端 UI 调研与视觉设计](docs/ui-design.md)
- [全阶段算法审计与验收报告](docs/validation.md)
- [Release Candidate 发布说明](docs/release-candidate.md)

## License

[MIT](LICENSE)
