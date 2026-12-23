# 语法分析组合工具 — 需求规格与追踪矩阵 v1.0-rc1

## 1. 目标与范围

面向编译原理教学与实验，输入上下文无关文法（CFG）和待分析符号串，分别执行 LL(1)、算符优先、LR(0) 语法分析并展示完整的中间集合、分析表、LR(0) 状态自动机拓扑图、冲突诊断与可交互逐步推导/归约回放；同时提供左递归消除与左公因子提取两类文法变换。

各算法严格遵守其对应的文法类别边界，不承诺任意 CFG 都能无损转换为 LL(1) 或算符优先文法。

当前版本（`v1.0.0-rc.1`，B6 阶段）已完成从纯 Go 算法引擎、OpenAPI 契约、Vue 3 + CodeMirror 6 交互工作台、LR(0) 自动机与三类算法联动回放、课堂演示模式到 Go `embed` 单文件独立运行的完整交付准备。公开文档不包含任何个人隐私或内部资料。

## 2. 输入与符号约定

- 文法每行定义一条或多条产生式，左部与右部以 `->` 或 `→` 分隔，右部候选以 `|` 分隔。
- 符号之间以空格分隔（例如 `E -> E + T | T`）；非终结符由产生式左部定义，第一条产生式左部默认为开始符号。
- 空产生式右部使用 `ε` 单独表示；`#` 为保留结束标记，不允许出现在文法产生式中，用户无需在待分析串末尾手动追加。
- 待分析串默认以空格分隔终结符（例如 `id + id * id`）；当文法非空终结符集合中所有终结符均为单字符时，允许紧凑输入（例如 `cdd`）。
- 支持空输入串（`""` 或 `"ε"`）。非法文法、非法符号串或超规模输入必须返回明确诊断信息（含 1-based 错误行号与错误分类码）。
- 文法变换不覆盖原始输入，输出改写后的新文法与逐步变换说明，支持一键载入继续分析。

## 3. 功能需求追踪矩阵（RTM）

| ID | 功能模块 | 验收标准 | 当前状态 | 核心实现与验证索引 |
|---|---|---|---|---|
| G01 | 文法输入、解析与文件加载 | 合法产生式解析正确，非法输入返回精准行号；Web 支持 CodeMirror 高亮、示例加载与纯文本文件导入 | 已完成并验收 | `backend/internal/grammar/grammar.go`、`frontend/src/components/GrammarEditor.vue`；`grammar_test.go`、`workbench.test.ts`、`tests/e2e/browser_acceptance.mjs` |
| L01 | FIRST / FOLLOW / SELECT | 完整集合与手算一致，支持多级可空非终结符 | 已完成并验收 | `backend/internal/analysis/ll1.go`；`TestB2ExactLL1Sets`、`TestAuditLL1MultiLevelNullable` |
| L02 | LL(1) 预测分析表 | 保留并高亮所有冲突候选；表冲突或左递归时 `isLL1=false` | 已完成并验收 | `ll1.go`、`LL1ResultView.vue`；`TestLL1Conflict`、`TestAuditLL1UnproductiveLeftRecursion` |
| L03 | LL(1) 符号串分析与回放 | 合法串 `accepted`、非法串 `rejected`、冲突/超限 `inconclusive`；逐步回放联动表项与产生式 | 已完成并验收 | `ll1.go`、`TracePanel.vue`；`TestB5StepMetadataSemantics`、`b5_features.test.ts` |
| T01 | 左递归检测与消除 | 无左递归直接短路；消除直接和可处理间接左递归；记录自环、防组合爆炸、报错不可处理可空前缀循环 | 已完成并验收 | `backend/internal/analysis/transform.go`、`TransformResultView.vue`；`TestB2AuditNoLeftRecursionShortCircuit`、`TestAuditLeftRecursionExpansionExplosion`、`TestB2BoundedLanguagePreservation` |
| T02 | 左公因子提取 | 支持多级最长公共前缀提取并保留空后缀，输出分步改写日志 | 已完成并验收 | `transform.go`、`TransformResultView.vue`；`TestAuditMultiLevelLeftFactoring`、`TestB2BoundedLanguagePreservation` |
| O01 | FIRSTVT / LASTVT | 完整集合与手算一致 | 已完成并验收 | `backend/internal/analysis/operator.go`；`TestB2ExactOperatorSetsAndHandleReduction` |
| O02 | 算符优先表与冲突判定 | 正确生成 `<`、`=`、`>` 关系并保留冲突；拒绝空产生式与相邻非终结符 | 已完成并验收 | `operator.go`、`OperatorResultView.vue`；`TestOperatorRejectGrammar`、`TestAuditOperatorConflictGrammar` |
| O03 | 算符优先分析与回放 | 识别最左素短语句柄并归约，回放高亮矩阵单元格与栈内句柄段 | 已完成并验收 | `operator.go`、`TracePanel.vue`；`TestAuditOperatorListGrammar`、`TestB5StepMetadataSemantics` |
| R01 | LR(0) 项目集规范族与自动机 | 增广、CLOSURE、GOTO、状态去重完整；SVG 自动机拓扑图支持缩放平移与节点/项目集/表联动 | 已完成并验收 | `backend/internal/analysis/lr0.go`、`LR0AutomatonGraph.vue`、`automatonLayout.ts`；`TestB2ExactLR0Automaton`、`b5_features.test.ts` |
| R02 | LR(0) ACTION / GOTO 表 | 完整保留移进/归约及归约/归约冲突 | 已完成并验收 | `lr0.go`、`LR0ResultView.vue`；`TestLR0Conflict`、`TestAuditLR0ConflictsAndDeduplication` |
| R03 | LR(0) 符号串分析与回放 | 移进/归约回放实时联动自动机状态与转移边；冲突表返回 `inconclusive` | 已完成并验收 | `lr0.go`、`LR0ResultView.vue`；`TestB5StepMetadataSemantics`、`TestAuditLR0CyclicUnitReductionConflict` |
| U01 | 可视化工作台与演示模式 | 原创桌面 IDE 布局、可调/折叠面板、深浅主题、快照一致性保护、7 类错误诊断、课堂演示模式、Markdown/JSON 导出 | 已完成并验收 | `WorkbenchView.vue`、`useAnalyzer.ts`、`usePlayback.ts`、`exportResult.ts`；`b6_edge_audit.test.ts`、`tests/e2e/browser_acceptance.mjs` |
| P01 | 独立生产运行与打包 | Go `embed` 单文件同源服务（Linux + Windows amd64 交叉构建）、开发/打包脚本与非 root Dockerfile | 已完成并验收 | `backend/internal/webui/`、`scripts/build-release.sh`、`Dockerfile`；`TestStaticServingPreservesAPIContract`、`b6_standalone_e2e.log` |
| V01 | 全阶段验证与证据链 | 保留原始 AI Baseline、B1—B6 缺陷复现前后日志、安全审计日志、CI 与多分辨率截图证据 | 已完成并验收 | `ai-baseline` 分支、`.github/workflows/ci.yml`、`docs/validation.md`、`private/evidence/` |

## 4. 资源与安全边界

- 默认文法规模上限：最多 200 条产生式、100 个非终结符、150 个终结符、单条产生式右部最多 64 个符号、文法总符号数最多 2000 个。
- 默认输入 token 上限：1000 个。
- 单次分析执行上限：最多 10000 步、分析栈深度上限 2000、累计轨迹快照符号总数上限 200000；超限时按剩余预算截断终止快照并返回 `inconclusive`。
- 自动机与变换保护：LR(0) 状态数上限 1000 个（前端拓扑图 `>40` 状态提示、`>120` 状态自动降级明细表）；左公因子提取步数上限 500 步；变换展开上限为 2000 条产生式、20000 总符号、单条右部 256 符号。
- HTTP 请求体大小上限：1 MiB，拒绝未知 JSON 字段与多余 JSON 载荷。
