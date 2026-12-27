package analysis

import (
	"fmt"
	"strings"

	"github.com/Dailen233/compiler-analysis-tool/backend/internal/grammar"
)

const (
	maxFactorSteps         = 500
	maxExpandedProductions = 2000
	maxExpandedSymbols     = 20000
	maxExpandedRightLength = 256
)

// TransformResult 保存文法改写（左递归消除 / 左公因子提取）的结果与步骤。
type TransformResult struct {
	Grammar       grammar.Grammar `json:"grammar"`
	Steps         []string        `json:"steps"`
	Error         string          `json:"error,omitempty"`
	LeftRecursive []string        `json:"leftRecursive"`
	LeftFactored  bool            `json:"leftFactored"`
}

func alternatives(g grammar.Grammar) map[string][][]string {
	out := map[string][][]string{}
	for _, p := range g.Productions {
		out[p.Left] = append(out[p.Left], grammar.Clone(p.Right))
	}
	return out
}

func uniqueName(g grammar.Grammar, a string) string {
	name := a + "'"
	for grammar.Contains(g.Nonterminals, name) || grammar.Contains(g.Terminals, name) {
		name += "'"
	}
	return name
}

func rebuild(g grammar.Grammar, rules map[string][][]string) grammar.Grammar {
	g.Productions = []grammar.Production{}
	g.Terminals = []string{}
	for _, a := range g.Nonterminals {
		seen := grammar.Set{}
		for _, rhs := range rules[a] {
			if !seen.Add(strings.Join(rhs, " ")) {
				continue
			}
			g.Productions = append(g.Productions, grammar.Production{Left: a, Right: grammar.Clone(rhs)})
			for _, s := range rhs {
				if !g.IsNT(s) && !grammar.Contains(g.Terminals, s) {
					g.Terminals = append(g.Terminals, s)
				}
			}
		}
	}
	return g
}

func showRules(a string, rs [][]string) string {
	out := make([]string, 0, len(rs))
	for _, rhs := range rs {
		if len(rhs) == 0 {
			out = append(out, grammar.Epsilon)
		} else {
			out = append(out, strings.Join(rhs, " "))
		}
	}
	return a + " -> " + strings.Join(out, " | ")
}

func countRuleStats(rules map[string][][]string) (prods int, symbols int) {
	for _, rs := range rules {
		prods += len(rs)
		for _, rhs := range rs {
			symbols += len(rhs)
		}
	}
	return prods, symbols
}

// LeftRecursive 使用首符号可达性（包含可空前缀）检测存在左递归的非终结符。
func LeftRecursive(g grammar.Grammar) []string {
	first := map[string]grammar.Set{}
	for _, a := range g.Nonterminals {
		first[a] = grammar.Set{}
	}
	for changed := true; changed; {
		changed = false
		for _, p := range g.Productions {
			if first[p.Left].Union(firstSequence(p.Right, first, g)) {
				changed = true
			}
		}
	}
	return findLeftRecursive(g, first)
}

func findLeftRecursive(g grammar.Grammar, first map[string]grammar.Set) []string {
	edges := map[string]grammar.Set{}
	for _, a := range g.Nonterminals {
		edges[a] = grammar.Set{}
	}
	for _, p := range g.Productions {
		for _, s := range p.Right {
			if !g.IsNT(s) {
				break
			}
			edges[p.Left].Add(s)
			if !first[s][grammar.Epsilon] {
				break
			}
		}
	}
	out := []string{}
	for _, a := range g.Nonterminals {
		seen := grammar.Set{}
		var visit func(string) bool
		visit = func(b string) bool {
			if !seen.Add(b) {
				return false
			}
			for c := range edges[b] {
				if c == a || visit(c) {
					return true
				}
			}
			return false
		}
		if visit(a) {
			out = append(out, a)
		}
	}
	return out
}

// EliminateLeftRecursion 执行标准有序替换以消除直接和可处理的间接左递归。
// 若文法本身不存在左递归，则直接返回原始文法并给出明确提示，避免无意义的展开。
func EliminateLeftRecursion(g grammar.Grammar) TransformResult {
	lr := LeftRecursive(g)
	r := TransformResult{
		Grammar:       g,
		Steps:         []string{},
		LeftRecursive: lr,
	}
	if len(lr) == 0 {
		r.Steps = append(r.Steps, "文法不存在左递归，无需变换")
		return r
	}

	lrSet := grammar.Set{}
	for _, nt := range lr {
		lrSet.Add(nt)
	}

	rules := alternatives(g)
	order := grammar.Clone(g.Nonterminals)
	for i, a := range order {
		if !lrSet[a] {
			continue
		}
		for _, b := range order[:i] {
			if !lrSet[b] {
				continue
			}
			next := [][]string{}
			seen := grammar.Set{}
			expanded := false
			nextSymbols := 0
			for _, rhs := range rules[a] {
				if len(rhs) > 0 && rhs[0] == b {
					expanded = true
					for _, replacement := range rules[b] {
						if len(replacement)+len(rhs)-1 > maxExpandedRightLength {
							r.Error = fmt.Sprintf("左递归消除展开后单条产生式右部长度超过 %d 上限", maxExpandedRightLength)
							return r
						}
						cand := append(grammar.Clone(replacement), rhs[1:]...)
						if seen.Add(strings.Join(cand, " ")) {
							next = append(next, cand)
							nextSymbols += len(cand)
							if len(next) > maxExpandedProductions {
								r.Error = fmt.Sprintf("左递归消除展开后产生式数量超过 %d 上限", maxExpandedProductions)
								return r
							}
							if nextSymbols > maxExpandedSymbols {
								r.Error = fmt.Sprintf("左递归消除展开后符号总数超过 %d 上限", maxExpandedSymbols)
								return r
							}
						}
					}
				} else if seen.Add(strings.Join(rhs, " ")) {
					next = append(next, rhs)
					nextSymbols += len(rhs)
				}
			}
			if expanded {
				r.Steps = append(r.Steps, fmt.Sprintf("在 %s 中展开 %s", a, b))
			}
			rules[a] = next
			if totalProds, totalSyms := countRuleStats(rules); totalProds > maxExpandedProductions {
				r.Error = fmt.Sprintf("左递归消除展开后产生式数量超过 %d 上限", maxExpandedProductions)
				return r
			} else if totalSyms > maxExpandedSymbols {
				r.Error = fmt.Sprintf("左递归消除展开后符号总数超过 %d 上限", maxExpandedSymbols)
				return r
			}
		}
		alpha, beta := [][]string{}, [][]string{}
		removedSelfLoop := false
		for _, rhs := range rules[a] {
			if len(rhs) > 0 && rhs[0] == a {
				if len(rhs) > 1 {
					alpha = append(alpha, rhs[1:])
				} else {
					removedSelfLoop = true
				}
			} else {
				beta = append(beta, rhs)
			}
		}
		if len(beta) == 0 {
			r.Error = "无法使用标准变换：非终结符 " + a + " 无非递归候选"
			return r
		}
		// [DEF-02] B1 修复；后续在 ai-baseline 上复现实验：记录自环产生式的移除过程。
		if removedSelfLoop {
			r.Steps = append(r.Steps, fmt.Sprintf("移除 %s 的自环产生式 %s -> %s", a, a, a))
		}
		if len(alpha) == 0 {
			rules[a] = beta
			continue
		}
		fresh := uniqueName(g, a)
		g.Nonterminals = append(g.Nonterminals, fresh)
		rules[a] = [][]string{}
		for _, rhs := range beta {
			rules[a] = append(rules[a], append(grammar.Clone(rhs), fresh))
		}
		for _, rhs := range alpha {
			rules[fresh] = append(rules[fresh], append(grammar.Clone(rhs), fresh))
		}
		rules[fresh] = append(rules[fresh], []string{})
		r.Steps = append(r.Steps, "消除 "+a+" 的直接左递归: "+showRules(a, rules[a])+"; "+showRules(fresh, rules[fresh]))

		if totalProds, totalSyms := countRuleStats(rules); totalProds > maxExpandedProductions {
			r.Error = fmt.Sprintf("左递归消除展开后产生式数量超过 %d 上限", maxExpandedProductions)
			return r
		} else if totalSyms > maxExpandedSymbols {
			r.Error = fmt.Sprintf("左递归消除展开后符号总数超过 %d 上限", maxExpandedSymbols)
			return r
		}
	}
	transformed := rebuild(g, rules)
	if len(transformed.Productions) > maxExpandedProductions {
		r.Error = fmt.Sprintf("左递归消除展开后产生式数量超过 %d 上限", maxExpandedProductions)
		return r
	}
	if transformed.TotalSymbols() > maxExpandedSymbols {
		r.Error = fmt.Sprintf("左递归消除展开后符号总数超过 %d 上限", maxExpandedSymbols)
		return r
	}
	if remain := LeftRecursive(transformed); len(remain) > 0 {
		r.Error = "标准有序替换后仍存在可空前缀左递归，请先手工改写: " + strings.Join(remain, ", ")
		return r
	}
	r.Grammar = transformed
	return r
}

func commonPrefix(a, b []string) []string {
	n := 0
	for n < len(a) && n < len(b) && a[n] == b[n] {
		n++
	}
	return grammar.Clone(a[:n])
}

func startsWith(xs, prefix []string) bool {
	if len(xs) < len(prefix) {
		return false
	}
	for i, v := range prefix {
		if xs[i] != v {
			return false
		}
	}
	return true
}

// Factor 迭代提取每个非终结符产生式中的最长公共左前缀。
func Factor(g grammar.Grammar) TransformResult {
	r := TransformResult{
		Grammar:       g,
		Steps:         []string{},
		LeftRecursive: []string{},
	}
	rules := alternatives(g)
	for step := 0; step < maxFactorSteps; step++ {
		changed := false
		for _, a := range g.Nonterminals {
			rs := rules[a]
			best := []string{}
			for i, x := range rs {
				for _, y := range rs[i+1:] {
					if p := commonPrefix(x, y); len(p) > len(best) {
						best = p
					}
				}
			}
			if len(best) == 0 {
				continue
			}
			fresh := uniqueName(g, a)
			g.Nonterminals = append(g.Nonterminals, fresh)
			remaining := [][]string{}
			for _, rhs := range rs {
				if startsWith(rhs, best) {
					rules[fresh] = append(rules[fresh], grammar.Clone(rhs[len(best):]))
				} else {
					remaining = append(remaining, rhs)
				}
			}
			rules[a] = append(remaining, append(grammar.Clone(best), fresh))
			r.Steps = append(r.Steps, "提取 "+a+" 的左公因子 "+strings.Join(best, " ")+": "+showRules(a, rules[a])+"; "+showRules(fresh, rules[fresh]))
			if totalProds, totalSyms := countRuleStats(rules); totalProds > maxExpandedProductions {
				r.Error = fmt.Sprintf("左公因子提取后产生式数量超过 %d 上限", maxExpandedProductions)
				return r
			} else if totalSyms > maxExpandedSymbols {
				r.Error = fmt.Sprintf("左公因子提取后符号总数超过 %d 上限", maxExpandedSymbols)
				return r
			}
			changed = true
			break
		}
		if !changed {
			r.Grammar = rebuild(g, rules)
			r.LeftFactored = true
			return r
		}
	}
	r.Error = "提取左公因子达到次数上限"
	return r
}
