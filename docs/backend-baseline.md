# 后端 AI Baseline 记录

## 1. 基线来源与保存规则

- 分支：`ai-baseline`（远程 `origin/ai-baseline`）
- 最终基线提交 SHA：`c20dda745a40e4e7e734343ef1529e98a7dfdf7d`
- 历史保护：`ai-baseline` 分支保持完全只读，不做任何修改或历史重写；所有工程化重构与修复均在独立分支 `feat/backend-foundation` 上进行。

## 2. 基线原始目录结构

```text
backend/
├── go.mod
├── main.go
└── analysis/
    ├── grammar.go
    ├── ll1.go
    ├── operator.go
    ├── lr0.go
    ├── transform.go
    └── analysis_test.go
```

## 3. 未修改基线的本机首次实测结果

在 `ai-baseline` (`c20dda745a40e4e7e734343ef1529e98a7dfdf7d`) 上不做任何改动，使用本机 `go1.27.4 linux/amd64` 执行验证（完整原始日志保存于本机私有目录 `private/evidence/baseline_c20dda74.log`）：

| 检查命令 | 退出码 | 实际结果 |
|---|---|---|
| `go build ./...` | `0` | 编译通过 |
| `go test -v -count=1 ./...` | `0` | `backend/analysis` 9/9 测试通过；`backend` 主包无测试文件 |
| `go vet ./...` | `0` | 无静态告警 |
| `go test -cover ./...` | `0` | `backend/analysis` 覆盖率 `92.6%`；`backend` 主包 `0.0%` |

## 4. 基线代码审计摘要

尽管初始 AI 基线能够通过自身携带的 9 个基础用例，但在独立工程审查与边界测试中发现了以下结构与算法问题（详见 `docs/validation.md`）：

1. **工程结构与规范不足**：HTTP 入口、路由与模型耦合在 `backend/main.go` 且无任何测试；所有 `.go` 文件未经 `gofmt` 格式化；`/api/health` 未限制 HTTP 方法；`/api/analyze` 在校验 `method` 前即执行分词且错误响应结构不统一。
2. **算法边界缺陷（DEF-01 ~ DEF-04）**：
   - `DEF-01`：无终结符出口的纯左递归文法（如 `S -> S a`）因 `FIRST` 为空被误判为 `IsLL1 = true`。
   - `DEF-02`：`EliminateLeftRecursion` 静默丢弃自环产生式 `A -> A`，未在变换步骤 `Steps` 中记录。
   - `DEF-03`：`EliminateLeftRecursion` 的有序替换缺乏产生式数量上限保护，链式文法会触发 $2^N$ 组合爆炸（14 层输入即膨胀至 16383 条产生式）。
   - `DEF-04`：当文法不含终结符（如 `S -> ε`）时，`Grammar.Tokens("abc")` 误触发单字符切分，报错指向 `"a"` 而非原始 token `"abc"`。
