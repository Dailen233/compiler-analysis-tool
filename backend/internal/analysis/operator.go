package analysis

import (
	"fmt"
	"strings"

	"github.com/Dailen233/compiler-analysis-tool/backend/internal/grammar"
)

// OperatorResult 保存算符优先分析的 FIRSTVT、LASTVT、优先表及冲突诊断。
type OperatorResult struct {
	FirstVT   map[string]grammar.Set         `json:"firstVT"`
	LastVT    map[string]grammar.Set         `json:"lastVT"`
	Table     map[string]map[string][]string `json:"table"`
	Conflicts []string                       `json:"conflicts"`
	Errors    []string                       `json:"errors"`
	Valid     bool                           `json:"valid"`
}

// Operator 校验算符文法并计算 FIRSTVT、LASTVT 及算符优先关系表。
func Operator(g grammar.Grammar) OperatorResult {
	r := OperatorResult{
		FirstVT:   map[string]grammar.Set{},
		LastVT:    map[string]grammar.Set{},
		Table:     map[string]map[string][]string{},
		Conflicts: []string{},
		Errors:    []string{},
	}
	for _, x := range g.Nonterminals {
		r.FirstVT[x] = grammar.Set{}
		r.LastVT[x] = grammar.Set{}
	}
	for _, x := range append(grammar.Clone(g.Terminals), grammar.End) {
		r.Table[x] = map[string][]string{}
	}
	for _, p := range g.Productions {
		if len(p.Right) == 0 {
			r.Errors = append(r.Errors, "不允许空产生式: "+p.String())
		}
		for i := 0; i+1 < len(p.Right); i++ {
			if g.IsNT(p.Right[i]) && g.IsNT(p.Right[i+1]) {
				r.Errors = append(r.Errors, "相邻非终结符: "+p.String())
			}
		}
	}
	for changed := true; changed; {
		changed = false
		for _, p := range g.Productions {
			n := len(p.Right)
			if n == 0 {
				continue
			}
			left, right := p.Right[0], p.Right[n-1]
			if g.IsNT(left) {
				if r.FirstVT[p.Left].Union(r.FirstVT[left]) {
					changed = true
				}
				if n >= 2 && !g.IsNT(p.Right[1]) && r.FirstVT[p.Left].Add(p.Right[1]) {
					changed = true
				}
			} else if r.FirstVT[p.Left].Add(left) {
				changed = true
			}
			if g.IsNT(right) {
				if r.LastVT[p.Left].Union(r.LastVT[right]) {
					changed = true
				}
				if n >= 2 && !g.IsNT(p.Right[n-2]) && r.LastVT[p.Left].Add(p.Right[n-2]) {
					changed = true
				}
			} else if r.LastVT[p.Left].Add(right) {
				changed = true
			}
		}
	}
	put := func(a, b, rel string) {
		if !grammar.Contains(r.Table[a][b], rel) {
			r.Table[a][b] = append(r.Table[a][b], rel)
		}
	}
	for _, p := range g.Productions {
		for i, a := range p.Right {
			if i+1 < len(p.Right) {
				b := p.Right[i+1]
				if !g.IsNT(a) && !g.IsNT(b) {
					put(a, b, "=")
				}
				if !g.IsNT(a) && g.IsNT(b) {
					for _, x := range r.FirstVT[b].Sorted() {
						put(a, x, "<")
					}
				}
				if g.IsNT(a) && !g.IsNT(b) {
					for _, x := range r.LastVT[a].Sorted() {
						put(x, b, ">")
					}
				}
			}
			if i+2 < len(p.Right) && !g.IsNT(a) && g.IsNT(p.Right[i+1]) && !g.IsNT(p.Right[i+2]) {
				put(a, p.Right[i+2], "=")
			}
		}
	}
	for _, x := range r.FirstVT[g.Start].Sorted() {
		put(grammar.End, x, "<")
	}
	for _, x := range r.LastVT[g.Start].Sorted() {
		put(x, grammar.End, ">")
	}
	put(grammar.End, grammar.End, "=")
	for _, a := range append(grammar.Clone(g.Terminals), grammar.End) {
		for _, b := range append(grammar.Clone(g.Terminals), grammar.End) {
			if len(r.Table[a][b]) > 1 {
				r.Conflicts = append(r.Conflicts, fmt.Sprintf("P[%s,%s]: %v", a, b, r.Table[a][b]))
			}
		}
	}
	r.Valid = len(r.Errors) == 0 && len(r.Conflicts) == 0
	return r
}

type opSymbol struct {
	terminal string
	nts      grammar.Set
}

func opStack(stack []opSymbol) []string {
	out := make([]string, 0, len(stack))
	for _, x := range stack {
		if x.nts == nil {
			out = append(out, x.terminal)
		} else {
			out = append(out, "{"+strings.Join(x.nts.Sorted(), ",")+"}")
		}
	}
	return out
}

func previousTerminal(stack []opSymbol, start int) int {
	for i := start; i >= 0; i-- {
		if stack[i].nts == nil {
			return i
		}
	}
	return -1
}

func unitClosure(g grammar.Grammar, s grammar.Set) {
	for changed := true; changed; {
		changed = false
		for _, p := range g.Productions {
			if len(p.Right) == 1 && g.IsNT(p.Right[0]) && s[p.Right[0]] && s.Add(p.Left) {
				changed = true
			}
		}
	}
}

// ParseOperator 使用算符优先关系表对输入终结符串执行归约分析。
func ParseOperator(g grammar.Grammar, r OperatorResult, tokens []string) grammar.Trace {
	return parseOperatorWithLimits(g, r, tokens, grammar.DefaultTraceLimits())
}

func parseOperatorWithLimits(g grammar.Grammar, r OperatorResult, tokens []string, limits grammar.TraceLimits) grammar.Trace {
	tr := grammar.Trace{Steps: []grammar.Step{}}
	stack := []opSymbol{{terminal: grammar.End}}
	input := append(grammar.Clone(tokens), grammar.End)
	reject := func(msg string) grammar.Trace {
		tr.Reject(opStack(stack), input, msg)
		return tr
	}
	inconclusive := func(msg string) grammar.Trace {
		tr.Inconclusive(opStack(stack), input, msg)
		return tr
	}
	if !r.Valid {
		if len(r.Errors) > 0 {
			return inconclusive("文法不是合法算符文法，无法进行算符优先分析")
		}
		if len(r.Conflicts) > 0 {
			return inconclusive("算符优先关系表存在冲突，无法进行确定性分析")
		}
		return inconclusive("文法不满足算符优先条件")
	}
	for step := 0; step < limits.MaxSteps; step++ {
		snap := opStack(stack)
		if !tr.CheckLimits(snap, input, limits) {
			return tr
		}
		j := previousTerminal(stack, len(stack)-1)
		if j < 0 {
			return inconclusive("分析栈缺少终结符标记")
		}
		a, b := stack[j].terminal, input[0]
		if a == grammar.End && b == grammar.End {
			if len(stack) == 2 && stack[1].nts != nil && stack[1].nts[g.Start] {
				tr.AcceptWithMeta(snap, input, "接受", &grammar.StepMeta{
					Kind:          "accept",
					LeftTerminal:  a,
					RightTerminal: b,
					Relation:      "=",
				})
				return tr
			}
			tr.RejectWithMeta(snap, input, "未归约至开始符号", &grammar.StepMeta{
				Kind:          "reject",
				LeftTerminal:  a,
				RightTerminal: b,
			})
			return tr
		}
		rel := r.Table[a][b]
		if len(rel) == 0 {
			tr.RejectWithMeta(snap, input, fmt.Sprintf("%s 与 %s 之间无优先关系", a, b), &grammar.StepMeta{
				Kind:          "reject",
				LeftTerminal:  a,
				RightTerminal: b,
			})
			return tr
		}
		if len(rel) > 1 {
			tr.InconclusiveWithMeta(snap, input, fmt.Sprintf("%s 与 %s 存在多优先关系冲突", a, b), &grammar.StepMeta{
				Kind:          "inconclusive",
				LeftTerminal:  a,
				RightTerminal: b,
			})
			return tr
		}
		if rel[0] == "<" || rel[0] == "=" {
			if b == grammar.End {
				tr.RejectWithMeta(snap, input, "不能移进结束标记", &grammar.StepMeta{
					Kind:          "reject",
					LeftTerminal:  a,
					RightTerminal: b,
					Relation:      rel[0],
				})
				return tr
			}
			tr.AddWithMeta(snap, input, "移进 "+b+" ("+rel[0]+")", &grammar.StepMeta{
				Kind:          "shift",
				Terminal:      b,
				LeftTerminal:  a,
				RightTerminal: b,
				Relation:      rel[0],
			})
			stack = append(stack, opSymbol{terminal: b})
			input = input[1:]
			continue
		}
		// 沿终结符关系向左搜索最左素短语的左边界。
		right := j
		for {
			left := previousTerminal(stack, right-1)
			if left < 0 {
				return reject("未找到句柄左边界")
			}
			boundary := r.Table[stack[left].terminal][stack[right].terminal]
			if len(boundary) == 0 {
				return reject("句柄内部优先关系缺失")
			}
			if len(boundary) > 1 {
				return inconclusive("句柄内部优先关系存在冲突")
			}
			if boundary[0] == "<" {
				j = left + 1
				break
			}
			if boundary[0] != "=" {
				return reject("非法句柄边界")
			}
			right = left
		}
		handle := stack[j:]
		candidates := grammar.Set{}
		for _, p := range g.Productions {
			if len(p.Right) != len(handle) {
				continue
			}
			if len(p.Right) == 1 && g.IsNT(p.Right[0]) {
				continue
			}
			match := true
			for i, s := range p.Right {
				if g.IsNT(s) {
					if !handle[i].nts[s] {
						match = false
						break
					}
				} else if handle[i].nts != nil || handle[i].terminal != s {
					match = false
					break
				}
			}
			if match {
				candidates.Add(p.Left)
			}
		}
		if len(candidates) == 0 {
			tr.RejectWithMeta(snap, input, "句柄无法匹配产生式", &grammar.StepMeta{
				Kind:          "reject",
				LeftTerminal:  a,
				RightTerminal: b,
				Relation:      ">",
				HandleStart:   grammar.IntPtr(j),
				Handle:        opStack(handle),
			})
			return tr
		}
		unitClosure(g, candidates)
		reducedList := candidates.Sorted()
		tr.AddWithMeta(snap, input, "归约至 {"+strings.Join(reducedList, ",")+"}", &grammar.StepMeta{
			Kind:          "reduce",
			LeftTerminal:  a,
			RightTerminal: b,
			Relation:      ">",
			HandleStart:   grammar.IntPtr(j),
			Handle:        opStack(handle),
			ReducedTo:     reducedList,
		})
		stack = append(stack[:j], opSymbol{nts: candidates})
	}
	// [DEF-05] 终止快照边界修复（v1.0.1）：循环退出后仍须检查栈和轨迹预算。
	// CheckLimits 超限时已记录截断后的 inconclusive 快照，直接返回以免重复记录。
	if !tr.CheckLimits(opStack(stack), input, limits) {
		return tr
	}
	return inconclusive(fmt.Sprintf("分析达到步数上限 %d", limits.MaxSteps))
}
