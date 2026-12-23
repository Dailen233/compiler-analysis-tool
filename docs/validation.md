# 后端算法审计与验证报告（B1 阶段）

## 1. 测试与运行环境

- 操作系统：Ubuntu Linux (`linux/amd64`)
- Go 版本：`go1.27.4`
- 基线分支与 SHA：`ai-baseline` (`c20dda745a40e4e7e734343ef1529e98a7dfdf7d`)
- 开发分支：`feat/backend-foundation`

## 2. 独立算法审计覆盖范围

针对重构后的后端核心引擎，围绕 10 类典型边界场景编写独立审计测试（`backend/internal/analysis/audit_test.go`、`backend/internal/grammar/audit_test.go`）：

1. 空产生式及多级可空非终结符（`A -> B | a | ε; B -> C | b | ε; C -> c | ε`）
2. `FIRST` / `FOLLOW` / `SELECT` 集计算与左递归非 LL(1) 判定
3. LL(1) 分析表 `FIRST/FIRST` 与 `FIRST/FOLLOW`（悬空 else 模型）冲突
4. 直接左递归、标准间接左递归、自环产生式、可空前缀左递归及链式展开组合爆炸
5. 多级左公因子提取与空后缀保留（`S -> a b c | a b d | a e | a`）
6. 算符优先分析的经典括号列表文法归约（`S -> ( L ) | a; L -> L , S | S`）与二义性冲突
7. LR(0) 项目集闭包、状态去重、增广符号命名冲突（已存在 `S'`）及空产生式（`S -> ε`）
8. LR(0) 移进/归约冲突与归约/归约冲突（`S -> A | B; A -> a; B -> a`）
9. 非法文法、保留符号（`#`、`ε`）与空终结符文法的非法输入串分词
10. 极端输入与循环推导的资源/步数上限保护

## 3. 发现的真实缺陷清单（修复前已复现）

所有缺陷均先编写复现测试并在修复前实测失败（日志保存于 `private/evidence/audit_before_fix.log`），随后独立修复并重新验证（日志保存于 `private/evidence/audit_after_fix.log`）。

### DEF-01：不可推导终结符串的左递归文法被误判为 LL(1)

- **原始代码位置**：`backend/analysis/ll1.go`（重构后 `backend/internal/analysis/ll1.go` `LL1` 函数）
- **复现输入**：`S -> S a`
- **预期行为**：左递归文法绝不是 LL(1) 文法，`IsLL1` 应为 `false` 并给出冲突/诊断说明。
- **实际行为（修复前）**：`FIRST(S)` 为空导致 `SELECT` 与分析表全空，`Conflicts` 为空，返回 `IsLL1 = true`。
- **根本原因**：`LL1` 仅通过预测分析表单元格长度 `> 1` 判断冲突，未对首符号可达性构成的左递归环路进行兜底校验。
- **修复方案**：在 `LL1` 中复用无循环依赖的 `findLeftRecursive(g, r.First)`；当表冲突为空但检测到左递归时，追加明确诊断并将 `IsLL1` 置为 `false`。

### DEF-02：左递归消除静默丢弃自环产生式 `A -> A`

- **原始代码位置**：`backend/analysis/transform.go`（重构后 `backend/internal/analysis/transform.go` `EliminateLeftRecursion` 函数）
- **复现输入**：`A -> A | a`
- **预期行为**：移除冗余自环 `A -> A` 并在 `Steps` 中记录改写说明，保证教学过程可解释。
- **实际行为（修复前）**：`A -> A` 被条件 `len(rhs) > 1` 静默忽略，`Steps` 为空数组。
- **根本原因**：直接左递归拆分逻辑仅收集 `len(rhs) > 1` 的 `alpha`，未对 `len(rhs) == 1 && rhs[0] == a` 的自环分支记录日志。
- **修复方案**：检测并标记自环移除，向 `Steps` 追加 `"移除 A 的自环产生式 A -> A"`。

### DEF-03：间接左递归有序替换缺乏产生式数量上限保护（指数级组合爆炸）

- **原始代码位置**：`backend/analysis/transform.go`（重构后 `backend/internal/analysis/transform.go` `EliminateLeftRecursion` 函数）
- **复现输入**：14 层反向链式文法 `A13 -> z; A12 -> A13 x12 | A13 y12; ...; A0 -> A1 x0 | A1 y0`（仅 27 条输入产生式，远低于 200 条接口限制）。
- **预期行为**：检测到展开膨胀超过安全上限时及时终止并返回清晰错误，防止内存耗尽。
- **实际行为（修复前）**：无任何上限校验与候选去重，14 层即展开出 16383 条产生式；若层数增至 25 层将触发千万级分配导致 OOM。
- **根本原因**：有序替换内层循环无限制 `append`，且未对展开后的重复候选做去重。
- **修复方案**：引入 `maxExpandedProductions = 2000` 保护阈值与展开去重；超限时立即中止并返回错误提示。

### DEF-04：无终结符文法下 `Grammar.Tokens` 误触发单字符切分

- **原始代码位置**：`backend/analysis/grammar.go`（重构后 `backend/internal/grammar/grammar.go` `Tokens` 方法）
- **复现输入**：文法 `S -> ε`，输入串 `"abc"`。
- **预期行为**：报错指出未知终结符 `"abc"`。
- **实际行为（修复前）**：因 `g.Terminals` 为空，循环 `for _, t := range g.Terminals` 未执行，`single` 保持 `true`，将 `"abc"` 拆分为 `["a", "b", "c"]` 并报错 `未知终结符 "a"`。
- **根本原因**：单字符紧凑模式判定遗漏了 `len(g.Terminals) > 0` 前置条件。
- **修复方案**：仅在 `len(g.Terminals) > 0` 且全部终结符均为单字符时启用紧凑切分。

## 4. 修复后验证结果

在 `feat/backend-foundation` 分支上完成重构与修复后的实测结果：

| 检查项 | 命令 | 结果 |
|---|---|---|
| 代码格式 | `gofmt -l backend/` | 无未格式化文件 |
| 编译检查 | `cd backend && go build ./...` | 通过（exit 0） |
| 单元测试 | `cd backend && go test -v -count=1 ./...` | 全部通过（0 failures，1 项预期 skip） |
| 静态检查 | `cd backend && go vet ./...` | 通过（exit 0） |
| 竞态检测 | `cd backend && go test -race ./...` | 通过（0 races） |
| 语句覆盖率 | `cd backend && go test -cover ./...` | `internal/analysis`: 94.2%，`internal/api`: 95.8%，`internal/grammar`: 76.1%，`cmd/server`: 0.0% |
| Diff 格式 | `git diff --check` | 通过（无空白/冲突标记错误） |

> 注：`TestAuditLR0CyclicUnitReductionStepLimit` 针对环状单元产生式 `S -> A; A -> B; B -> A | a` 在构造 LR(0) 表阶段即触发归约/归约冲突（`ACTION[3,a]: [r1 r3]`）而被安全拦截，因此在确定性执行前预期 `SKIP`。

## 5. B2 阶段核心算法正确性完善与验证

B2 阶段基于 B1 已验收提交 `f1e173fe9b2fdea2768c6ef7e36d344787fc5736` 创建 `feat/algorithm-hardening` 分支开展深度审计与加固。

### 5.1 新发现的真实缺陷（修复前日志：`private/evidence/b2_before_fix.log`）

- **B2-DEF-01（无左递归文法冗余全量展开）**：`EliminateLeftRecursion` 在 `LeftRecursive(g)` 为空时仍执行全部有序替换，导致无左递归的 14 层链式文法被误报产生式超限错误。修复后直接短路返回原文法并记录 `"文法不存在左递归，无需变换"`，且对含左递归的文法仅在左递归相关非终结符子图内展开。
- **B2-DEF-02（纯左递归文法 LL(1) 错误提示失准）**：对 `S -> S a`（预测分析表无单元格冲突，仅因左递归非 LL(1)），`ParseLL1` 此前硬编码报错 `"预测分析表存在冲突"`。修复后按实际原因区分提示，准确指出 `"文法存在左递归（S），无法进行确定性 LL(1) 分析"`。
- **B2-DEF-03（分析轨迹缺失三态区分）**：此前输入串非法拒绝与文法冲突/资源超限均仅表现为 `accepted: false`。修复后新增 `trace.status`（`accepted` / `rejected` / `inconclusive`）并保留 `accepted` 向后兼容。
- **B2-DEF-04（资源保护维度不完整）**：补充了文法单条右部长度（64）、总符号数（2000）、展开总符号数（20000）与展开右部长度（256），以及分析栈深度（2000）与累计轨迹规模（200000）保护。

### 5.2 B1 既有测试调整说明（保留原始证据）

- `TestAuditLeftRecursionExpansionExplosion`：B1 原始失败证据（无左递归 14 层链式展开至 16383 条产生式）完整保留于 `private/evidence/audit_before_fix.log`。因 B2-1 完善需求要求无左递归文法直接短路返回，原用例在 B2 拆分为两部分：`TestB2AuditNoLeftRecursionShortCircuit` 验证无左递归短路，`TestAuditLeftRecursionExpansionExplosion` 在链尾增加 `A13 -> A0 z | w` 形成真实间接左递归回路以验证展开上限保护。
- `TestAuditLR0CyclicUnitReductionConflict`：B1 中该测试曾尝试触发 LR(0) 步数上限并预期 `SKIP`。B2-4 确认该文法在构表阶段必然产生归约/归约冲突，因此将其改为直接断言冲突拒绝与 `inconclusive` 状态；步数、栈深度与轨迹规模上限另由 `TestB2TraceResourceLimits` 使用可控限制精确验证。

### 5.3 独立正确性验证与有界语言枚举

新增 `backend/internal/analysis/b2_audit_test.go` 覆盖：

- 经典表达式文法完整的 `FIRST`、`FOLLOW`、`SELECT` 精确集合断言（逐非终结符、逐产生式全集比对）。
- 算符优先完整的 `FIRSTVT`、`LASTVT` 精确集合与句柄归约候选序列断言。
- LR(0) 经典文法 `S -> C C; C -> c C | d` 全部 7 个状态的项目集内容签名与全部 10 条转移边精确校验。
- 有界语言枚举验证（`TestB2BoundedLanguagePreservation`）：通过最左推导有界 BFS 枚举直接左递归消除、间接左递归消除、多级左公因子提取（含空后缀）前后的短终结符串集合并确认完全一致。注：有界枚举属于强有力补充证据，不等同于对无限语言等价性的形式化证明。

### 5.4 B2 最终实测结果（日志：`private/evidence/final_verification_b2.log`）

- `gofmt -l backend/`：通过
- `go build ./...`：通过（exit 0）
- `go test -v -count=1 ./...`：全部通过（0 failures，0 skips）
- `go vet ./...`：通过（exit 0）
- `go test -race ./...`：通过（0 races）
- `go test -cover ./...`：`internal/analysis`: 91.3%，`internal/api`: 95.8%，`internal/grammar`: 61.3%，`cmd/server`: 0.0%
- HTTP API 冒烟测试：验证 `status` 三态响应（`accepted` / `rejected` / `inconclusive`）、左递归无递归短路、非法文法/超限请求 `400` 与优雅退出。

## 6. B5 阶段：结果一致性修复、交互可视化与多分辨率真实浏览器验收

### 6.1 B4 独立验收问题修复与实证

- **结果一致性（B5-1 3.1）**：
  - 修复前（`private/evidence/b5_before_fix.log`）：`b5_consistency_repro.test.ts` 复现修改输入或切换算法后旧结果未标记过期、且不同算法结果/轨迹可能错位的问题。
  - 修复后（`private/evidence/b5_after_fix.log`）：引入不可变 `AnalysisSnapshot` 单一数据源；编辑文法/输入串立即置 `isResultStale = true` 并禁用回放与「载入改写文法」；切换算法且未重新运行时 `matchedSnapshot` 为 `null`，彻底杜绝跨算法混显。
- **精细错误分类与行诊断（B5-1 3.2）**：
  - 后端 `grammar.Parse` 返回携带 1-based `Line` 的 `ParseError`，`/api/analyze` 返回可选 `errorCode` 与 `errorLine`。
  - 前端 `ApiError` 精准区分 `backend_offline`（含 Vite proxy 上游断开导致的 HTTP 5xx 非 JSON）、`network_error`、`server_error`、`invalid_grammar`、`input_lexical_error`、`parse_rejected`、`inconclusive`；离线实测截图中明确展示「后端服务不可用」与「重新连接并分析」恢复入口。

### 6.2 后端结构化元数据与前端测试覆盖

- 后端新增 `TestB5StepMetadataSemantics`（覆盖 LL(1) / 算符优先 / LR(0) 真实 `StepMeta` 与动作前快照语义）及 `handler_test.go` 的 `errorCode`/`errorLine` 断言。
- 前端新增 `b5_consistency_repro.test.ts` 与 `b5_features.test.ts`（总计 14/14 Vitest 测试通过），覆盖请求竞态、过期拦截、7 类错误分类、回放状态机与定时器清理、自动机节点/自环/平行边/规模保护、三大算法数据联动及可折叠布局。

### 6.3 真实多分辨率 Chrome 浏览器验收（零模拟数据）

在真实 Go 后端（`127.0.0.1:8081`）+ Vite 前端（`127.0.0.1:5173`）联调下，通过无头 Google Chrome + CDP 实测（日志保存于 `private/evidence/b5_browser_acceptance_online.log` 与 `private/evidence/b5_browser_acceptance_offline.log`）：

- 实测 CSS viewport 与 `devicePixelRatio`：
  - `1280×800` (`dpr=1`)：`scrollWidth === clientWidth === 1280`，无横向溢出。
  - `1920×1080` (`dpr=1`)：`scrollWidth === clientWidth === 1920`，无横向溢出。
  - `2560×1600` (`dpr=1`)：`scrollWidth === clientWidth === 2560`，无横向溢出。
- 实测通过全部 15+ 场景：默认 LL(1) 工作台、LL(1) 逐步回放与预测表联动、LL(1) 非法串拒绝与冲突无法判定、修改输入后过期横条与禁用回放、算符优先句柄高亮与矩阵联动、LR(0) 自动机拓扑图与节点/项目集/ACTION-GOTO 表联动、左栏折叠与真实拖动调宽（`368px → 448px`）、左递归消除/左公因子提取自动收起轨迹区、非法文法 CodeMirror 行高亮与诊断、真实本地 `.cfg` 文件上传（`DOM.setFileInputFiles`）、深浅主题切换、以及停掉后端后的离线诊断展示；在线全流程零控制台错误。

## 7. B6 阶段：安全审计、边界加固、独立生产运行与最终验收

### 7.1 依赖安全审计前后对比

- **审计前（`private/evidence/b6_npm_audit_before_all.json` / `b6_npm_audit_before_prod.json`）**：
  - 生产依赖（`--omit=dev`）：0 漏洞；
  - 全部依赖：12 漏洞（2 critical：`tinypool`/`vitest`；2 high：`parse5`/`jsdom`；8 moderate），并存在 `lucide-vue-next`、`whatwg-encoding`、`glob` 弃用提示。
- **审计后（`private/evidence/b6_npm_audit_after_all.json` / `b6_npm_audit_after_prod.json`）**：
  - 迁移至维护中的官方图标库 `@lucide/vue@^1.96.0`，升级 `vitest@^5.1.2`、`jsdom@^31.3.0`、`vue-tsc@^3.4.4`、`@vue/test-utils@^2.6.0`、`vite@^6.4.6`。
  - 生产依赖（`--omit=dev`）：**0 漏洞**；全部依赖降至 **5 moderate（0 critical，0 high）**，且全部来自测试库 `@vue/test-utils -> js-beautify` 上游链，不进入生产打包产物。

### 7.2 B6-P0 交互与边界缺陷修复实证

- 修复前失败日志：`private/evidence/b6_before_fix.log`（`b6_edge_audit.test.ts` 6/6 精准复现异步错误污染、慢健康检查覆盖在线态、全局 `Space`/`Arrow` 劫持按钮与弹窗、Markdown 表格 `|` 未转义）。
- 修复后通过日志：`private/evidence/b6_after_fix.log`（4 个前端测试文件 **21/21 全部通过**，新增复制失败真实反馈与演示模式切换验证）。

### 7.3 独立生产单二进制与多分辨率浏览器验收

- 执行 `./scripts/build-release.sh`（日志 `private/evidence/b6_release_build.log`）成功构建：
  - Linux amd64 静态独立程序 `dist/release/compiler-analysis-tool-linux-amd64`（7.1 MB）
  - Windows amd64 交叉编译程序 `dist/release/compiler-analysis-tool-windows-amd64.exe`（7.3 MB，注：未在 Windows 实机运行，仅完成交叉编译与 PE32+ 格式校验）
- 停止全部开发服务器后，直接启动独立 Linux 程序监听 `http://127.0.0.1:18086`，运行仓库内可复现脚本 `tests/e2e/browser_acceptance.mjs`（日志 `private/evidence/b6_standalone_e2e.log`）：
  - `1280×800`、`1920×1080`、`2560×1600`（`dpr=1`）均零横向溢出；
  - 验证自适应空间分配（1080p 下 LL(1) 预测分析表完整展示、全部 17 步轨迹一屏可见）、课堂演示模式、LR(0) 自动机“当前 / →目标 / ACC”语义、间接左递归变换后一键载入继续 LL(1)、真实文件导入、深浅主题及离线/恢复闭环，在线全流程零控制台错误。

## 8. 已知局限与发布前人工确认项

- 标准有序左递归消除不支持需消空预处理才能暴露的可空前缀左递归（如 `S -> A S a | b; A -> ε`），已明确检测并报错提示手工改写；左公因子提取仅处理直接公共左前缀。
- 语法树 / 归约树可视化按要求暂缓，以保证不展示与算符优先多候选归约语义冲突的伪语法树。
- Windows amd64 独立可执行程序已完成交叉编译与 SHA256 校验，但因当前环境为 Linux，正式对外分发前需在真实 Windows 环境执行一次启动验收。
- `@vue/test-utils -> js-beautify` 链的 5 条开发期 moderate 告警待上游更新后随常规升级消除，不影响生产静态产物安全。
