package analysis

import (
    "fmt"
    "sort"
    "strings"
    "unicode/utf8"
)

const Epsilon = "ε"
const End = "#"

type Production struct {
    Left string `json:"left"`
    Right []string `json:"right"`
}

type Grammar struct {
    Start string `json:"start"`
    Nonterminals []string `json:"nonterminals"`
    Terminals []string `json:"terminals"`
    Productions []Production `json:"productions"`
}

type Set map[string]bool

func (s Set) Add(x string) bool {
    if s[x] { return false }
    s[x] = true
    return true
}
func (s Set) Union(other Set) bool {
    changed := false
    for x := range other { if s.Add(x) { changed = true } }
    return changed
}
func (s Set) Sorted() []string {
    out := make([]string, 0, len(s))
    for x := range s { out = append(out, x) }
    sort.Strings(out)
    return out
}

func contains(xs []string, x string) bool {
    for _, y := range xs { if y == x { return true } }
    return false
}
func clone(xs []string) []string { return append([]string{}, xs...) }
func (g Grammar) IsNT(x string) bool { return contains(g.Nonterminals, x) }

func ParseGrammar(text string) (Grammar, error) {
    g := Grammar{}
    seen := Set{}
    for i, line := range strings.Split(text, "\n") {
        line = strings.TrimSpace(line)
        if line == "" { continue }
        line = strings.ReplaceAll(line, "→", "->")
        parts := strings.Split(line, "->")
        if len(parts) != 2 { return g, fmt.Errorf("第 %d 行：需要一个 ->", i+1) }
        lhs := strings.TrimSpace(parts[0])
        if len(strings.Fields(lhs)) != 1 || lhs == Epsilon || lhs == End || strings.Contains(lhs, "|") {
            return g, fmt.Errorf("第 %d 行：非法产生式左部", i+1)
        }
        if !contains(g.Nonterminals, lhs) { g.Nonterminals = append(g.Nonterminals, lhs) }
        if g.Start == "" { g.Start = lhs }
        for _, alt := range strings.Split(parts[1], "|") {
            syms := strings.Fields(alt)
            if len(syms) == 0 { return g, fmt.Errorf("第 %d 行：空产生式请写 ε", i+1) }
            if len(syms) == 1 && syms[0] == Epsilon { syms = []string{} }
            if contains(syms, Epsilon) || contains(syms, End) {
                return g, fmt.Errorf("第 %d 行：ε 必须单独出现，# 是保留符号", i+1)
            }
            key := lhs + " -> " + strings.Join(syms, " ")
            if seen.Add(key) { g.Productions = append(g.Productions, Production{lhs,syms}) }
        }
    }
    if g.Start == "" { return g, fmt.Errorf("文法不能为空") }
    for _, p := range g.Productions {
        for _, s := range p.Right {
            if !g.IsNT(s) && !contains(g.Terminals,s) { g.Terminals = append(g.Terminals,s) }
        }
    }
    return g,nil
}

func (g Grammar) Tokens(input string) ([]string,error) {
    input = strings.TrimSpace(input)
    if input == "" || input == Epsilon { return []string{},nil }
    toks := strings.Fields(input)
    if len(toks) == 1 && !contains(g.Terminals,toks[0]) {
        single := true
        for _, t := range g.Terminals { if utf8.RuneCountInString(t) != 1 { single = false } }
        if single {
            toks = []string{}
            for _, c := range input { toks = append(toks,string(c)) }
        }
    }
    for _, t := range toks { if !contains(g.Terminals,t) { return nil,fmt.Errorf("未知终结符 %q（多字符 token 请用空格分隔）",t) } }
    return toks,nil
}

func (p Production) String() string {
    rhs := strings.Join(p.Right," ")
    if rhs == "" { rhs = Epsilon }
    return p.Left+" -> "+rhs
}

type Step struct {
    Number int `json:"number"`
    Stack []string `json:"stack"`
    Input []string `json:"input"`
    Action string `json:"action"`
}
type Trace struct {
    Accepted bool `json:"accepted"`
    Steps []Step `json:"steps"`
    Error string `json:"error,omitempty"`
}
func (t *Trace) Add(stack,input []string, action string) {
    t.Steps=append(t.Steps, Step{len(t.Steps)+1,clone(stack),clone(input),action})
}
func (t *Trace) Fail(stack,input []string,reason string) {
    t.Error=reason
    t.Add(stack,input,"拒绝: "+reason)
}
