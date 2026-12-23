package analysis

import (
	"fmt"
	"strings"

	"github.com/Dailen233/compiler-analysis-tool/backend/internal/grammar"
)

const maxParseSteps = 10000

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
	t := grammar.Trace{Steps: []grammar.Step{}}
	stack := []string{grammar.End, g.Start}
	input := append(grammar.Clone(tokens), grammar.End)
	if !r.IsLL1 {
		t.Fail(stack, input, "预测分析表存在冲突")
		return t
	}
	for i := 0; i < maxParseSteps; i++ {
		top, a := stack[len(stack)-1], input[0]
		if top == grammar.End && a == grammar.End {
			t.Add(stack, input, "接受")
			t.Accepted = true
			return t
		}
		if g.IsNT(top) {
			cell := r.Table[top][a]
			if len(cell) != 1 {
				t.Fail(stack, input, fmt.Sprintf("M[%s,%s] 无唯一产生式", top, a))
				return t
			}
			p := g.Productions[cell[0]]
			t.Add(stack, input, p.String())
			stack = stack[:len(stack)-1]
			for j := len(p.Right) - 1; j >= 0; j-- {
				stack = append(stack, p.Right[j])
			}
		} else {
			if top != a {
				t.Fail(stack, input, fmt.Sprintf("期望 %s，实际 %s", top, a))
				return t
			}
			t.Add(stack, input, "匹配 "+a)
			stack = stack[:len(stack)-1]
			input = input[1:]
		}
	}
	t.Fail(stack, input, "分析达到步数上限")
	return t
}
