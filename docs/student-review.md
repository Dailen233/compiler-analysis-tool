# 基线复现实验与正式版增量修复

本页说明在 AI 辅助下开展的代码审查、缺陷复现、修改与本机回归测试，区分早期 AI 辅助工程开发中的既有修复与正式版新增修复，不改写历史提交。

## 1. 两个工作区的关系

使用 Git Worktree 在同一个仓库中同时检出两个版本。研究工作区以原始 AI 基线 `c20dda7` 为起点（本机 `study/ai-baseline-review`），正式工作区以 `v1.0.0` 为起点（`feat/student-boundary-fix`）。B1 已将原 `backend/analysis/` 重构为 `backend/internal/analysis/` 和 `backend/internal/grammar/`，所以文件路径不同。基线复现实验不需要将旧目录的代码直接合并到正式版。

## 2. 基线复现实验（历史缺陷，原 B1 已修复）

| 编号 | 测试输入 | 原始现象 | 修改后现象 | 研究分支本机提交 |
|---|---|---|---|---|
| DEF-01 | `S -> S a` | FIRST 和 SELECT 为空，表无冲突，却判为 LL(1) | 左递归检测阻止误判 | `95bb9d6` |
| DEF-02 | `A -> A \| a` | 正确保留 `A -> a`，移除自环但步骤为空 | 明确记录自环移除 | `4f046b4` |
| DEF-04 | `S -> ε`，输入 `abc` | 将输入误拆分为单字符，报告未知终结符 a | 报告完整未知 token abc | `1dd302e` |

学生在 AI 指导下于本机复现、执行修改和测试。原基线 9 项测试与新增 3 项测试全部通过（本机研究分支日志）。这些是对已有 B1 缺陷的复现实验，不宣传为学生在 B1 阶段独立发现的缺陷。

| 编号 | 原始路径（相对 backend） | 正式版对应代码 | 正式版历史回归测试 |
|---|---|---|---|
| DEF-01 | analysis/ll1.go | [internal/analysis/ll1.go](../backend/internal/analysis/ll1.go) | TestAuditLL1UnproductiveLeftRecursion |
| DEF-02 | analysis/transform.go | [internal/analysis/transform.go](../backend/internal/analysis/transform.go) | TestAuditLeftRecursionSelfLoop |
| DEF-04 | analysis/grammar.go | [internal/grammar/grammar.go](../backend/internal/grammar/grammar.go) | TestAuditTokensEmptyTerminals |

## 3. DEF-05：正式版新缺陷与增量修复

修复提交：[4759f52](https://github.com/Dailen233/compiler-analysis-tool/commit/4759f52b02110c122aae376540a1bd37738b900a)。

**根因：** 三类分析器在循环内检查资源限制，但达到步数限制退出循环后，直接写入终止快照。最后一次栈变化和新快照可能超出预算。修复在记录终止快照前复用 `CheckLimits`；如果超限，该方法已截断快照、写入 inconclusive 结果，因此直接返回，不重复记录。

- LL(1)：[parseLL1WithLimits](../backend/internal/analysis/ll1.go)
- 算符优先：[parseOperatorWithLimits](../backend/internal/analysis/operator.go)
- LR(0)：[parseLR0WithLimits](../backend/internal/analysis/lr0.go)
- 回归测试：[TestStudentTerminalSnapshotLimits](../backend/internal/analysis/student_limits_test.go)

在文法 `S -> a a`、输入 `a a`、最大分析步数 1 下，学生本机修复前后日志记录如下：

| 算法 | 累计符号上限 | 修复前 | 修复后 |
|---|---:|---:|---:|
| LL(1) | 5 | 11 | 5 |
| 算符优先 | 4 | 8 | 4 |
| LR(0) | 4 | 9 | 4 |

三个子测试均通过：结果必须为 inconclusive，累计符号不超限，任一步分析栈深度不超限。该缺陷是一类共用边界问题的三个修复位置，并非三个独立算法缺陷。

## 4. 验证与答辩定位

在正式版本的 `backend/` 目录执行：

```bash
go test -v -count=1 ./internal/analysis -run '^TestStudentTerminalSnapshotLimits$'
go test -race -count=1 ./...
go vet ./...
```

源码搜索 `[DEF-01]`、`[DEF-02]`、`[DEF-04]`、`[DEF-05]` 可定位关键逻辑与新增测试。私有证据保存在本机主工作区 `private/evidence/student/`（含 before/after 日志、changes.diff、研究分支最终回归日志；截图单独保留）。研究分支提交仅在本机验证，未经推送不保证可从 GitHub 访问。正式交付以 main 上的修订版本为准。
