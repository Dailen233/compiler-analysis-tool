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

## 5. 已知局限与后续规划

- 标准有序左递归消除不支持需要消空预处理才能暴露的可空前缀左递归（如 `S -> A S a | b; A -> ε`），当前已明确检测并报错提示手工改写。
- 左公因子提取当前仅针对同一非终结符的直接公共前缀，不自动展开间接左公因子。
- `cmd/server` 主函数进程启动逻辑尚未单独编写进程级单测（已通过 HTTP API 冒烟测试验证）。
- 下一阶段（B2）将实现 Vue 3 + TypeScript 前端界面，并补充端到端联调测试。
