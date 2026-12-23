# 后端架构与 API 设计

## 1. 分层架构

后端采用纯 Go 标准库实现，遵循单向依赖原则，将入口、HTTP 协议、算法引擎与公共文法模型彻底解耦：

```text
backend/
├── go.mod
├── cmd/server/
│   └── main.go              # 启动 HTTP 服务、超时配置与 SIGINT/SIGTERM 优雅退出
└── internal/
    ├── grammar/             # 基础领域模型（零外部依赖）
    │   ├── grammar.go       # Grammar、Production、Set、Trace、Parse、Tokens、Limits
    │   ├── grammar_test.go
    │   └── audit_test.go
    ├── analysis/            # 核心编译分析算法（仅依赖 internal/grammar）
    │   ├── ll1.go           # FIRST/FOLLOW/SELECT、LL(1) 预测分析表与分析器
    │   ├── operator.go      # FIRSTVT/LASTVT、算符优先表与句柄归约分析器
    │   ├── lr0.go           # 增广文法、CLOSURE/GOTO、ACTION/GOTO 表与分析器
    │   ├── transform.go     # 左递归检测与消除、左公因子提取
    │   ├── analysis_test.go # 基线回归测试
    │   └── audit_test.go    # 边界与缺陷审计测试
    └── api/                 # HTTP 传输层（依赖 internal/grammar 与 internal/analysis）
        ├── handler.go       # 路由注册、JSON 编解码、输入校验与统一错误响应
        └── handler_test.go  # httptest 单元测试
```

### 依赖关系

`cmd/server` -> `internal/api` -> (`internal/analysis`, `internal/grammar`)，`internal/analysis` -> `internal/grammar`。

## 2. HTTP API 协议

默认监听地址：`127.0.0.1:8081`（可通过 `COMPILER_ADDR` 覆盖）。

### 2.1 `GET /api/health`

健康检查端点，仅允许 `GET`（其他方法返回 `405 Method Not Allowed`）。

响应示例（`200 OK`）：
```json
{"status":"ok"}
```

### 2.2 `POST /api/analyze`

执行指定文法分析或文法变换，仅允许 `POST`（其他方法返回 `405`）。

请求体（`Content-Type: application/json`，严格校验字段名，最大 1 MiB）：
```json
{
  "grammar": "S -> C C\nC -> c C | d",
  "input": "c d d",
  "method": "lr0"
}
```

- `method`：`ll1` | `operator` | `lr0` | `left-recursion` | `factor`。
- `grammar`：上下文无关文法文本。
- `input`：待分析符号串（当 `method` 为 `left-recursion` 或 `factor` 时忽略）。

响应体（`200 OK`）：
```json
{
  "grammar": {
    "start": "S",
    "nonterminals": ["S", "C"],
    "terminals": ["c", "d"],
    "productions": [
      {"left": "S", "right": ["C", "C"]},
      {"left": "C", "right": ["c", "C"]},
      {"left": "C", "right": ["d"]}
    ]
  },
  "result": { "...": "依 method 返回对应结构" },
  "trace": {
    "status": "accepted",
    "accepted": true,
    "steps": [
      {"number": 1, "stack": ["0"], "input": ["c", "d", "d", "#"], "action": "移进 s1"}
    ]
  }
}
```

错误响应约定：
- 请求方法错误：`405`，`{"error": "..."}` 并附带 `Allow` 响应头。
- 非法 JSON / 未知字段 / 非法 `method` / 非法文法 / 超出规模限制：`400`，`{"error": "..."}`。
- 文法合法但待分析输入串存在未知终结符或超长：`200`，仍返回 `grammar` 与静态分析 `result`，通过 `inputError` 字段说明输入错误且省略 `trace`。

## 3. 数据表示约定与 API 变更说明（B2）

- 集合（`FIRST`、`FOLLOW`、`SELECT`、`FIRSTVT`、`LASTVT`）序列化为 JSON object（`{"id": true}`）。
- 预测分析表、算符优先表、LR(0) ACTION 表的单元格均为数组，用于完整保留所有冲突候选。
- 产生式编号从 `0` 开始；LR(0) 结果中的 `productions[0]` 为增广产生式。
- `trace.steps[].stack` 从左到右表示栈底到栈顶；`input` 最左端为当前待读入符号。
- **B2/B3/B5 API 变更说明**：
  - 响应结构保持向后兼容：`trace` 新增 `status` 字段（`"accepted"` | `"rejected"` | `"inconclusive"`），同时保留原有 `trace.accepted` 布尔字段（仅当 `status == "accepted"` 时为 `true`）。
  - 输入规模约束较 B1 有所收紧：`ValidateLimits` 新增单条产生式右部长度（64）与文法总符号数（2000）限制，超限时 `/api/analyze` 返回 `400` 与具体超限项说明。
  - 终止快照截断契约：当分析过程触发栈深度（2000）或累计轨迹符号规模（200000）上限时，最终 `inconclusive` 终止步骤的 `stack`/`input` 快照按剩余预算截断（以 `"..."` 标记），严格保证累计轨迹规模与栈深度不越界。
  - **B5（OpenAPI v0.4.0）结构化联动与诊断扩展（全可选字段，向后兼容）**：
    - `trace.steps[].meta`（`StepMeta`）：提供各分析器执行当下的真实结构化元数据（`kind`、`nonterminal`、`terminal`、`production`、`leftTerminal`、`rightTerminal`、`relation`、`handleStart`、`handle`、`reducedTo`、`state`、`nextState`、`gotoFromState`、`transitionSymbol`、`actionCode`），支撑前端可靠联动表格、项目集与自动机，杜绝脆弱的动作字符串正则解析。
    - 时间语义明确约定：`trace.steps[i].stack` 与 `trace.steps[i].input` 均为**执行该步 `action` 之前**的分析栈与剩余输入快照。
    - 错误响应新增可选 `errorCode`（`invalid_grammar` / `grammar_limit_exceeded` / `invalid_json` / `invalid_method` / `method_not_allowed`）与 1-based `errorLine` 字段，供 CodeMirror 编辑器精确定位错误行。
  - 完整 OpenAPI 契约见 `docs/api/openapi.yaml`。
