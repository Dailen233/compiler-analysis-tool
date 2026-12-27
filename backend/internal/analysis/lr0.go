package analysis

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/Dailen233/compiler-analysis-tool/backend/internal/grammar"
)

const maxLR0States = 1000

// Item 表示一条 LR(0) 项目（产生式编号及圆点位置）。
type Item struct {
	Production int `json:"production"`
	Dot        int `json:"dot"`
}

// Transition 表示 LR(0) 状态自动机的一条状态转移边。
type Transition struct {
	From   int    `json:"from"`
	Symbol string `json:"symbol"`
	To     int    `json:"to"`
}

// LR0Result 保存 LR(0) 增广文法、项目集规范族及 ACTION/GOTO 分析表。
type LR0Result struct {
	Augmented   []grammar.Production        `json:"productions"`
	States      [][]Item                    `json:"states"`
	Transitions []Transition                `json:"transitions"`
	Action      map[int]map[string][]string `json:"action"`
	Goto        map[int]map[string]int      `json:"goto"`
	Conflicts   []string                    `json:"conflicts"`
	Valid       bool                        `json:"valid"`
	Error       string                      `json:"error,omitempty"`
}

func closure(ps []grammar.Production, nts grammar.Set, seeds []Item) []Item {
	seen := map[Item]bool{}
	items := make([]Item, 0, len(seeds))
	push := func(i Item) {
		if !seen[i] {
			seen[i] = true
			items = append(items, i)
		}
	}
	for _, i := range seeds {
		push(i)
	}
	for k := 0; k < len(items); k++ {
		i := items[k]
		p := ps[i.Production]
		if i.Dot >= len(p.Right) {
			continue
		}
		s := p.Right[i.Dot]
		if !nts[s] {
			continue
		}
		for n, q := range ps {
			if q.Left == s {
				push(Item{Production: n, Dot: 0})
			}
		}
	}
	sort.Slice(items, func(a, b int) bool {
		if items[a].Production != items[b].Production {
			return items[a].Production < items[b].Production
		}
		return items[a].Dot < items[b].Dot
	})
	return items
}

func itemKey(items []Item) string {
	var b strings.Builder
	for _, i := range items {
		fmt.Fprintf(&b, "%d:%d;", i.Production, i.Dot)
	}
	return b.String()
}

// LR0 构造文法的增广产生式、LR(0) 项目集规范族与 ACTION/GOTO 表。
func LR0(g grammar.Grammar) LR0Result {
	start := g.Start + "'"
	for g.IsNT(start) || grammar.Contains(g.Terminals, start) {
		start += "'"
	}
	ps := append([]grammar.Production{{Left: start, Right: []string{g.Start}}}, g.Productions...)
	nts := grammar.Set{}
	for _, n := range g.Nonterminals {
		nts.Add(n)
	}
	nts.Add(start)
	r := LR0Result{
		Augmented:   ps,
		States:      [][]Item{},
		Transitions: []Transition{},
		Action:      map[int]map[string][]string{},
		Goto:        map[int]map[string]int{},
		Conflicts:   []string{},
	}
	initial := closure(ps, nts, []Item{{Production: 0, Dot: 0}})
	r.States = append(r.States, initial)
	known := map[string]int{itemKey(initial): 0}
	symbols := append(grammar.Clone(g.Terminals), g.Nonterminals...)
	for i := 0; i < len(r.States); i++ {
		for _, s := range symbols {
			seeds := []Item{}
			for _, it := range r.States[i] {
				p := ps[it.Production]
				if it.Dot < len(p.Right) && p.Right[it.Dot] == s {
					seeds = append(seeds, Item{Production: it.Production, Dot: it.Dot + 1})
				}
			}
			if len(seeds) == 0 {
				continue
			}
			next := closure(ps, nts, seeds)
			key := itemKey(next)
			j, ok := known[key]
			if !ok {
				if len(r.States) >= maxLR0States {
					r.Error = "项目集超过 1000 状态限制"
					return r
				}
				j = len(r.States)
				known[key] = j
				r.States = append(r.States, next)
			}
			r.Transitions = append(r.Transitions, Transition{From: i, Symbol: s, To: j})
		}
	}
	for i := range r.States {
		r.Action[i] = map[string][]string{}
		r.Goto[i] = map[string]int{}
	}
	put := func(i int, s, a string) {
		if !grammar.Contains(r.Action[i][s], a) {
			r.Action[i][s] = append(r.Action[i][s], a)
		}
	}
	terms := append(grammar.Clone(g.Terminals), grammar.End)
	for _, edge := range r.Transitions {
		if g.IsNT(edge.Symbol) {
			r.Goto[edge.From][edge.Symbol] = edge.To
		} else {
			put(edge.From, edge.Symbol, fmt.Sprintf("s%d", edge.To))
		}
	}
	for i, items := range r.States {
		for _, it := range items {
			p := ps[it.Production]
			if it.Dot != len(p.Right) {
				continue
			}
			if it.Production == 0 {
				put(i, grammar.End, "acc")
			} else {
				for _, s := range terms {
					put(i, s, fmt.Sprintf("r%d", it.Production))
				}
			}
		}
		for _, s := range terms {
			if len(r.Action[i][s]) > 1 {
				r.Conflicts = append(r.Conflicts, fmt.Sprintf("ACTION[%d,%s]: %v", i, s, r.Action[i][s]))
			}
		}
	}
	r.Valid = len(r.Conflicts) == 0
	return r
}

// ParseLR0 使用 LR(0) 分析表对输入终结符串执行移进-归约分析。
func ParseLR0(r LR0Result, tokens []string) grammar.Trace {
	return parseLR0WithLimits(r, tokens, grammar.DefaultTraceLimits())
}

func parseLR0WithLimits(r LR0Result, tokens []string, limits grammar.TraceLimits) grammar.Trace {
	tr := grammar.Trace{Steps: []grammar.Step{}}
	states := []int{0}
	syms := []string{}
	input := append(grammar.Clone(tokens), grammar.End)
	snapshot := func() []string {
		out := make([]string, 0, 1+len(syms)*2)
		out = append(out, strconv.Itoa(states[0]))
		for i, s := range syms {
			out = append(out, s, strconv.Itoa(states[i+1]))
		}
		return out
	}
	inconclusive := func(s string) grammar.Trace {
		tr.Inconclusive(snapshot(), input, s)
		return tr
	}
	if !r.Valid {
		if r.Error != "" {
			return inconclusive("LR(0) 自动机构建未完成: " + r.Error)
		}
		return inconclusive("LR(0) 分析表存在冲突，无法进行确定性分析")
	}
	for step := 0; step < limits.MaxSteps; step++ {
		snap := snapshot()
		if !tr.CheckLimits(snap, input, limits) {
			return tr
		}
		state := states[len(states)-1]
		lookahead := input[0]
		cell := r.Action[state][lookahead]
		if len(cell) == 0 {
			tr.RejectWithMeta(snap, input, fmt.Sprintf("ACTION[%d,%s] 无可用动作", state, lookahead), &grammar.StepMeta{
				Kind:     "reject",
				State:    grammar.IntPtr(state),
				Terminal: lookahead,
			})
			return tr
		}
		if len(cell) > 1 {
			tr.InconclusiveWithMeta(snap, input, fmt.Sprintf("ACTION[%d,%s] 存在多动作冲突", state, lookahead), &grammar.StepMeta{
				Kind:     "inconclusive",
				State:    grammar.IntPtr(state),
				Terminal: lookahead,
			})
			return tr
		}
		act := cell[0]
		if act == "acc" {
			tr.AcceptWithMeta(snap, input, "接受", &grammar.StepMeta{
				Kind:       "accept",
				State:      grammar.IntPtr(state),
				Terminal:   lookahead,
				ActionCode: act,
			})
			return tr
		}
		n, err := strconv.Atoi(act[1:])
		if err != nil {
			return inconclusive("动作格式非法: " + act)
		}
		if act[0] == 's' {
			tr.AddWithMeta(snap, input, "移进 "+act, &grammar.StepMeta{
				Kind:             "shift",
				State:            grammar.IntPtr(state),
				NextState:        grammar.IntPtr(n),
				Terminal:         lookahead,
				TransitionSymbol: lookahead,
				ActionCode:       act,
			})
			syms = append(syms, lookahead)
			states = append(states, n)
			input = input[1:]
		} else if act[0] == 'r' {
			if n < 0 || n >= len(r.Augmented) {
				return inconclusive("归约产生式编号越界")
			}
			p := r.Augmented[n]
			k := len(p.Right)
			if k > len(syms) {
				return inconclusive("归约长度超出栈")
			}
			gotoFrom := states[len(states)-1-k]
			next, ok := r.Goto[gotoFrom][p.Left]
			if !ok {
				return inconclusive("GOTO 缺失")
			}
			tr.AddWithMeta(snap, input, "归约 "+p.String(), &grammar.StepMeta{
				Kind:             "reduce",
				State:            grammar.IntPtr(state),
				GotoFromState:    grammar.IntPtr(gotoFrom),
				NextState:        grammar.IntPtr(next),
				Terminal:         lookahead,
				Nonterminal:      p.Left,
				Production:       grammar.IntPtr(n),
				TransitionSymbol: p.Left,
				ActionCode:       act,
			})
			syms = syms[:len(syms)-k]
			states = states[:len(states)-k]
			syms = append(syms, p.Left)
			states = append(states, next)
		} else {
			return inconclusive("未知动作: " + act)
		}
	}
	// [DEF-05] 终止快照边界修复（v1.0.1）：循环退出后仍须检查栈和轨迹预算。
	// CheckLimits 超限时已记录截断后的 inconclusive 快照，直接返回以免重复记录。
	if !tr.CheckLimits(snapshot(), input, limits) {
		return tr
	}
	return inconclusive(fmt.Sprintf("分析达到步数上限 %d", limits.MaxSteps))
}
