# 后端 AI Baseline

Go 标准库实现，不需要第三方 Go 依赖。建议先运行原始测试再修改；此文档不宣称测试已经通过。

```bash
cd backend
go version
go test -v ./...
go vet ./...
go run .
```

默认服务仅监听 127.0.0.1:8081，可通过 COMPILER_ADDR 修改。

```bash
curl -sS http://127.0.0.1:8081/api/health
curl -sS -H 'Content-Type: application/json' \
  -d '{"grammar":"S -> C C\\nC -> c C | d","input":"c d d","method":"lr0"}' \
  http://127.0.0.1:8081/api/analyze
```

method: ll1 / operator / lr0 / left-recursion / factor。
集合以 JSON object（符号为键、true 为值）表示；分析表单元格为候选数组；产生式编号从 0 开始（LR(0) 的 0 号为增广产生式）。分析 trace 的 stack 顺序为栈底到栈顶，input 左端是下一个待分析符号。

已知范围：文法符号以空格分隔；标准有序左递归消除不能保证处理所有可空前缀循环；分析过程和项目集有数量限制。下一阶段实现前端和更全面的真实边界测试。
