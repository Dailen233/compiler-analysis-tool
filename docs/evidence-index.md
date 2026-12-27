# 课程设计报告证据与开发演进索引

本索引汇总 **Compiler Analysis Tool** 从初始 AI 基线到 `v1.0.1` 修订版的完整可追溯工程记录（所有私有原始日志与截图均保存在 `.gitignore` 忽略的本机 `private/evidence/` 目录，未上传至公开仓库）。

## 1. 开发阶段与分支演进

| 阶段 | 分支 | 关键提交 | 核心里程碑 |
|---|---|---|---|
| Baseline | `ai-baseline`（只读保留） | `c20dda7` | 初始 AI 生成后端快照（9 个基础单测通过，覆盖率 92.6%） |
| B1 | `feat/backend-foundation` | `73d9c72` → `f1e173f` | 工程化分层重构（`cmd/server`、`internal/grammar`/`analysis`/`api`）、独立算法审计并修复 DEF-01~04 |
| B2 | `feat/algorithm-hardening` | `f7ad777` → `e079af5` | 无左递归短路优化、资源上限保护、`trace.status` 三态语义、完整集合/LR(0) 自动机/有界语言枚举验收 |
| B3/B4 | `feat/web-workbench` | `3cbc844` → `b5639e8` | OpenAPI 3.0 契约、终止快照截断修复、GitHub Actions CI、Vue 3 + CodeMirror 6 工作台与首批浏览器联调 |
| B5 | `feat/interactive-visualization` | `49fbbad` → `2fbbfa5` | 后端结构化 `StepMeta` / `errorLine`、不可变快照一致性、LR(0) 自动机拓扑图、三类算法逐步回放联动与两轮多分辨率视觉迭代 |
| B6/B7 | `feat/release-readiness` | `ec3b96d` → 最新 | 依赖安全审计、异步错误与键盘/导出边界修复、自适应空间与课堂演示模式、Go `embed` 单文件独立运行、强断言 E2E 与 Release Build 云端验证 |

## 2. 真实发现并修复的缺陷清单（均保留修复前后日志）

| 缺陷编号 | 发现阶段 | 缺陷概要 | 修复前证据（本机私有） | 修复后验证 |
|---|---|---|---|---|
| `DEF-01` | B1 | 无终结符出口纯左递归文法（`S -> S a`）被误判为 `IsLL1=true` | `private/evidence/audit_before_fix.log` | `TestAuditLL1UnproductiveLeftRecursion` |
| `DEF-02` | B1 | 左递归消除静默丢弃自环产生式 `A -> A` | `private/evidence/audit_before_fix.log` | `TestAuditLeftRecursionSelfLoop` |
| `DEF-03` | B1 | 间接左递归有序替换缺乏产生式数量上限保护（14 层膨胀至 16383 条） | `private/evidence/audit_before_fix.log` | `TestAuditLeftRecursionExpansionExplosion` |
| `DEF-04` | B1 | 无终结符文法（`S -> ε`）下 `Tokens("abc")` 误触发单字符切分 | `private/evidence/audit_before_fix.log` | `TestAuditTokensEmptyTerminals` |
| `B2-DEF-01` | B2 | 无左递归文法仍执行冗余全量有序替换展开 | `private/evidence/b2_before_fix.log` | `TestB2AuditNoLeftRecursionShortCircuit` |
| `B2-DEF-02` | B2 | 无表冲突但含左递归的文法，`ParseLL1` 误报“预测分析表存在冲突” | `private/evidence/b2_before_fix.log` | `TestB2AuditLL1LeftRecursionErrorMessage` |
| `B3-SNAP` | B3 | 轨迹资源超限触发时，终止快照未截断导致累计符号数越界 | 源码审查发现 | `TestTraceTerminalSnapshotRespectsLimits` |
| `B5-CONS` | B5 | 修改输入或切换算法时旧结果未标记过期，可能跨算法混显 | `private/evidence/b5_before_fix.log` | `b5_consistency_repro.test.ts` |
| `B6-DEF-01` | B6 | 在途请求修改文法/切算法后旧错误污染状态；慢健康检查覆盖在线态 | `private/evidence/b6_before_fix.log` | `b6_edge_audit.test.ts` (a/b/c/d) |
| `B6-DEF-02` | B6 | 全局 `Space`/`Arrow` 快捷键误劫持按钮焦点与已打开帮助弹窗 | `private/evidence/b6_before_fix.log` | `b6_edge_audit.test.ts` (DEF-02) |
| `B6-DEF-03` | B6 | Markdown 表格导出未转义 `|`；复制失败静默吞错 | `private/evidence/b6_before_fix.log` | `b6_edge_audit.test.ts` (DEF-03/03b) |

## 3. 安全审计、打包与浏览器验收证据

- **依赖安全审计前后对比**：`private/evidence/b6_npm_audit_before_*.json` vs `b6_npm_audit_after_*.json`（生产依赖 0 漏洞；全部依赖 12 → 5 moderate，Critical 2→0，High 2→0）。
- **多分辨率真实 Chrome 端到端验收**：仓库可复现脚本 `tests/e2e/browser_acceptance.mjs`，截图目录 `private/evidence/ui/b5/`、`b6/`、`b7/`。
- **最终完整回归与 `git diff --check` 证据**：`private/evidence/final_verification_b7.log`。

## 4. 基线复现实验与正式版增量修复

详见 [基线复现实验与正式版修复说明](student-review.md)。在独立 Worktree 的 `study/ai-baseline-review` 分支复现 DEF-01、DEF-02、DEF-04；正式版新发现的 DEF-05 在 `feat/student-boundary-fix` 修复（`4759f52`）。本机原始截图、日志及差异保存在 `private/evidence/student/`，未纳入公开仓库。
