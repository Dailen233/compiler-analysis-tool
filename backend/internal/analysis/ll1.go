package analysis

import (
	"fmt"
	"strings"

	"github.com/Dailen233/compiler-analysis-tool/backend/internal/grammar"
)

// LL1Result 保存 LL(1) 分析的集合、预测分析表与冲突诊断。
type LL1Result struct {
	First     map[string]grammar.Set      `json:"first"`
	Follow    map[string]grammar.Set      `json:"follow"`
	Select    []grammar.Set               `json:"select"`
	Table     map[string]map[string][]int `json:"table"`
	Conflicts []string                    `json:"conflicts"`
	IsLL1     bool                        `json:"isLL1"`
}

func firstSequence(seq []string, first map[string]grammar.Set, g grammar.Grammar) grammar.Set {
	out := grammar.Set{}
	for _, s := range seq {
		if !g.IsNT(s) {
			out.Add(s)
			return out
		}
		for x := range first[s] {
			if x != grammar.Epsilon {
				out.Add(x)
			}
		}
		if !first[s][grammar.Epsilon] {
			return out
		}
	}
	out.Add(grammar.Epsilon)
	return out
}

func (r LL1Result) hasTableConflict() bool {
	for _, row := range r.Table {
		for _, cell := range row {
			if len(cell) > 1 {
				return true
			}
		}
	}
	return false
}

// LL1 计算文法的 FIRST、FOLLOW、SELECT 集并构造预测分析表。
func LL1(g grammar.Grammar) LL1Result {
	r := LL1Result{
		First:     map[string]grammar.Set{},
		Follow:    map[string]grammar.Set{},
		Select:    []grammar.Set{},
		Table:     map[string]map[string][]int{},
		Conflicts: []string{},
	}
	for _, a := range g.Nonterminals {
		r.First[a] = grammar.Set{}
		r.Follow[a] = grammar.Set{}
		r.Table[a] = map[string][]int{}
	}
	for changed := true; changed; {
		changed = false
		for _, p := range g.Productions {
			if r.First[p.Left].Union(firstSequence(p.Right, r.First, g)) {
				changed = true
			}
		}
	}
	r.Follow[g.Start].Add(grammar.End)
	for changed := true; changed; {
		changed = false
		for _, p := range g.Productions {
			for i, s := range p.Right {
				if !g.IsNT(s) {
					continue
				}
				suffix := firstSequence(p.Right[i+1:], r.First, g)
				if suffix[grammar.Epsilon] && r.Follow[s].Union(r.Follow[p.Left]) {
					changed = true
				}
				delete(suffix, grammar.Epsilon)
				if r.Follow[s].Union(suffix) {
					changed = true
				}
			}
		}
	}
	for i, p := range g.Productions {
		sel := firstSequence(p.Right, r.First, g)
		if sel[grammar.Epsilon] {
			delete(sel, grammar.Epsilon)
			sel.Union(r.Follow[p.Left])
		}
		r.Select = append(r.Select, sel)
		for _, t := range sel.Sorted() {
			r.Table[p.Left][t] = append(r.Table[p.Left][t], i)
		}
	}
	for _, n := range g.Nonterminals {
		for _, t := range append(grammar.Clone(g.Terminals), grammar.End) {
			if len(r.Table[n][t]) > 1 {
				r.Conflicts = append(r.Conflicts, fmt.Sprintf("M[%s,%s]: %v", n, t, r.Table[n][t]))
			}
		}
	}
	// [DEF-01] B1 修复；后续在 ai-baseline 上复现实验：空预测表不代表无左递归。
	if len(r.Conflicts) == 0 {
		if lr := findLeftRecursive(g, r.First); len(lr) > 0 {
			r.Conflicts = append(r.Conflicts, "存在左递归（非 LL(1) 文法）: "+strings.Join(lr, ", "))
		}
	}
	r.IsLL1 = len(r.Conflicts) == 0
	return r
}

// ParseLL1 使用 LL(1) 预测分析表对输入终结符串执行自顶向下分析。
func ParseLL1(g grammar.Grammar, r LL1Result, tokens []string) grammar.Trace {
	return parseLL1WithLimits(g, r, tokens, grammar.DefaultTraceLimits())
}

func parseLL1WithLimits(g grammar.Grammar, r LL1Result, tokens []string, limits grammar.TraceLimits) grammar.Trace {
	t := grammar.Trace{Steps: []grammar.Step{}}
	stack := []string{grammar.End, g.Start}
	input := append(grammar.Clone(tokens), grammar.End)
	if !r.IsLL1 {
		if r.hasTableConflict() {
			t.Inconclusive(stack, input, "预测分析表存在冲突，无法进行确定性 LL(1) 分析")
		} else if lr := findLeftRecursive(g, r.First); len(lr) > 0 {
			t.Inconclusive(stack, input, "文法存在左递归（"+strings.Join(lr, ", ")+"），无法进行确定性 LL(1) 分析")
		} else {
			t.Inconclusive(stack, input, "文法不满足 LL(1) 条件，无法进行确定性分析")
		}
		return t
	}
	for i := 0; i < limits.MaxSteps; i++ {
		if !t.CheckLimits(stack, input, limits) {
			return t
		}
		top, a := stack[len(stack)-1], input[0]
		if top == grammar.End && a == grammar.End {
			t.AcceptWithMeta(stack, input, "接受", &grammar.StepMeta{
				Kind:     "accept",
				Terminal: a,
			})
			return t
		}
		if g.IsNT(top) {
			cell := r.Table[top][a]
			if len(cell) == 0 {
				t.RejectWithMeta(stack, input, fmt.Sprintf("M[%s,%s] 无可用产生式", top, a), &grammar.StepMeta{
					Kind:        "reject",
					Nonterminal: top,
					Terminal:    a,
				})
				return t
			}
			if len(cell) > 1 {
				t.InconclusiveWithMeta(stack, input, fmt.Sprintf("M[%s,%s] 存在多候选冲突", top, a), &grammar.StepMeta{
					Kind:        "inconclusive",
					Nonterminal: top,
					Terminal:    a,
				})
				return t
			}
			prodIdx := cell[0]
			p := g.Productions[prodIdx]
			t.AddWithMeta(stack, input, p.String(), &grammar.StepMeta{
				Kind:        "expand",
				Nonterminal: top,
				Terminal:    a,
				Production:  grammar.IntPtr(prodIdx),
			})
			stack = stack[:len(stack)-1]
			for j := len(p.Right) - 1; j >= 0; j-- {
				stack = append(stack, p.Right[j])
			}
		} else {
			if top != a {
				t.RejectWithMeta(stack, input, fmt.Sprintf("期望 %s，实际 %s", top, a), &grammar.StepMeta{
					Kind:     "reject",
					Terminal: a,
				})
				return t
			}
			t.AddWithMeta(stack, input, "匹配 "+a, &grammar.StepMeta{
				Kind:     "match",
				Terminal: a,
			})
			stack = stack[:len(stack)-1]
			input = input[1:]
		}
	}
	// [DEF-05] 终止快照边界修复（v1.0.1）：循环退出后仍须检查栈和轨迹预算。
	// CheckLimits 超限时已记录截断后的 inconclusive 快照，直接返回以免重复记录。
	if !t.CheckLimits(stack, input, limits) {
		return t
	}
	t.Inconclusive(stack, input, fmt.Sprintf("分析达到步数上限 %d", limits.MaxSteps))
	return t
}
