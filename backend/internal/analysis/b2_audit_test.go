package analysis

import (
	"fmt"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/Dailen233/compiler-analysis-tool/backend/internal/grammar"
)

func assertExactSet(t *testing.T, label string, got grammar.Set, want ...string) {
	t.Helper()
	gotSorted := got.Sorted()
	wantSorted := append([]string{}, want...)
	sort.Strings(wantSorted)
	if !reflect.DeepEqual(gotSorted, wantSorted) {
		t.Errorf("%s: got %v, want %v", label, gotSorted, wantSorted)
	}
}

// boundedLanguage 通过有界 BFS 枚举文法在有限句型长度与派生步数内生成的短终结符串集合。
// 注意：有限枚举仅作为变换前后语言保持的补充验证证据，不等同于无限语言等价性的形式化证明。
func boundedLanguage(g grammar.Grammar, maxLen, maxDeriveSteps int) map[string]bool {
	type node struct {
		sent  []string
		steps int
	}
	lang := map[string]bool{}
	visited := map[string]bool{g.Start: true}
	queue := []node{{sent: []string{g.Start}, steps: 0}}

	byLeft := map[string][][]string{}
	for _, p := range g.Productions {
		byLeft[p.Left] = append(byLeft[p.Left], p.Right)
	}

	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]

		ntIdx := -1
		termCount := 0
		for i, s := range cur.sent {
			if g.IsNT(s) {
				if ntIdx == -1 {
					ntIdx = i
				}
			} else {
				termCount++
			}
		}
		if termCount > maxLen {
			continue
		}
		if ntIdx == -1 {
			lang[strings.Join(cur.sent, " ")] = true
			continue
		}
		if cur.steps >= maxDeriveSteps {
			continue
		}

		// 最左推导避免同一派生树被重复枚举
		nt := cur.sent[ntIdx]
		for _, rhs := range byLeft[nt] {
			next := make([]string, 0, len(cur.sent)-1+len(rhs))
			next = append(next, cur.sent[:ntIdx]...)
			next = append(next, rhs...)
			next = append(next, cur.sent[ntIdx+1:]...)
			if len(next) > maxLen+4 {
				continue
			}
			key := strings.Join(next, " ")
			if !visited[key] {
				visited[key] = true
				queue = append(queue, node{sent: next, steps: cur.steps + 1})
			}
		}
	}
	return lang
}

// TestB2AuditNoLeftRecursionShortCircuit 验证 B2-1：
// 不存在左递归的文法直接原样返回并给出明确提示，不执行无意义的有序替换展开。
func TestB2AuditNoLeftRecursionShortCircuit(t *testing.T) {
	var b strings.Builder
	const depth = 14
	for i := 0; i < depth; i++ {
		if i < depth-1 {
			fmt.Fprintf(&b, "A%d -> A%d x%d | A%d y%d\n", i, i+1, i, i+1, i)
		} else {
			fmt.Fprintf(&b, "A%d -> z\n", i)
		}
	}
	lines := strings.Split(strings.TrimSpace(b.String()), "\n")
	for i, j := 0, len(lines)-1; i < j; i, j = i+1, j-1 {
		lines[i], lines[j] = lines[j], lines[i]
	}
	g := mustGrammar(t, strings.Join(lines, "\n"))
	res := EliminateLeftRecursion(g)
	if res.Error != "" {
		t.Fatalf("non-left-recursive grammar should not fail, got: %s", res.Error)
	}
	if len(res.Grammar.Productions) != len(g.Productions) {
		t.Fatalf("expected original %d productions unchanged, got %d", len(g.Productions), len(res.Grammar.Productions))
	}
	if len(res.Steps) == 0 || !strings.Contains(res.Steps[0], "不存在左递归") {
		t.Fatalf("expected explicit no-left-recursion notice in steps, got %v", res.Steps)
	}
}

// TestB2AuditLL1LeftRecursionErrorMessage 验证 B2-3（B2-DEF-02）：
// 无预测表冲突但含左递归的文法，ParseLL1 返回 inconclusive 且错误提示明确指出左递归。
func TestB2AuditLL1LeftRecursionErrorMessage(t *testing.T) {
	g := mustGrammar(t, "S -> S a")
	r := LL1(g)
	tr := ParseLL1(g, r, mustTokens(t, g, "a"))
	if tr.Status != grammar.TraceInconclusive || tr.Accepted {
		t.Fatalf("expected inconclusive trace, got status=%q accepted=%v", tr.Status, tr.Accepted)
	}
	if !strings.Contains(tr.Error, "左递归") {
		t.Fatalf("expected error to mention left recursion, got %q", tr.Error)
	}
}

// TestB2TraceThreeStates 验证三种分析器的 accepted / rejected / inconclusive 三态语义。
func TestB2TraceThreeStates(t *testing.T) {
	// LL(1)
	gLL := mustGrammar(t, exprLL)
	rLL := LL1(gLL)
	if tr := ParseLL1(gLL, rLL, mustTokens(t, gLL, "id + id")); tr.Status != grammar.TraceAccepted || !tr.Accepted {
		t.Fatalf("LL1 accepted failed: %+v", tr)
	}
	if tr := ParseLL1(gLL, rLL, mustTokens(t, gLL, "id + * id")); tr.Status != grammar.TraceRejected || tr.Accepted {
		t.Fatalf("LL1 rejected failed: %+v", tr)
	}
	gLLConf := mustGrammar(t, "S -> a b | a c")
	if tr := ParseLL1(gLLConf, LL1(gLLConf), mustTokens(t, gLLConf, "a b")); tr.Status != grammar.TraceInconclusive || tr.Accepted {
		t.Fatalf("LL1 conflict should be inconclusive: %+v", tr)
	}

	// Operator
	gOp := mustGrammar(t, exprOP)
	rOp := Operator(gOp)
	if tr := ParseOperator(gOp, rOp, mustTokens(t, gOp, "id + id")); tr.Status != grammar.TraceAccepted || !tr.Accepted {
		t.Fatalf("Operator accepted failed: %+v", tr)
	}
	if tr := ParseOperator(gOp, rOp, mustTokens(t, gOp, "id + * id")); tr.Status != grammar.TraceRejected || tr.Accepted {
		t.Fatalf("Operator rejected failed: %+v", tr)
	}
	gOpAmb := mustGrammar(t, "E -> E + E | id")
	if tr := ParseOperator(gOpAmb, Operator(gOpAmb), mustTokens(t, gOpAmb, "id + id")); tr.Status != grammar.TraceInconclusive || tr.Accepted {
		t.Fatalf("Operator conflict should be inconclusive: %+v", tr)
	}

	// LR(0)
	gLR := mustGrammar(t, "S -> C C\nC -> c C | d")
	rLR := LR0(gLR)
	if tr := ParseLR0(rLR, mustTokens(t, gLR, "c d d")); tr.Status != grammar.TraceAccepted || !tr.Accepted {
		t.Fatalf("LR0 accepted failed: %+v", tr)
	}
	if tr := ParseLR0(rLR, mustTokens(t, gLR, "c d")); tr.Status != grammar.TraceRejected || tr.Accepted {
		t.Fatalf("LR0 rejected failed: %+v", tr)
	}
	if tr := ParseLR0(LR0(gOp), mustTokens(t, gOp, "id + id")); tr.Status != grammar.TraceInconclusive || tr.Accepted {
		t.Fatalf("LR0 conflict should be inconclusive: %+v", tr)
	}
}

// TestB2TraceResourceLimits 验证步数上限、栈深度上限与累计轨迹规模上限均可控触发 inconclusive。
func TestB2TraceResourceLimits(t *testing.T) {
	// LL(1) 步数、栈深度、轨迹规模限制
	gLL := mustGrammar(t, exprLL)
	rLL := LL1(gLL)
	toks := mustTokens(t, gLL, "( ( id + id ) * id )")

	if tr := parseLL1WithLimits(gLL, rLL, toks, grammar.TraceLimits{MaxSteps: 3, MaxStackDepth: 100, MaxTraceSymbols: 10000}); tr.Status != grammar.TraceInconclusive || !strings.Contains(tr.Error, "步数上限") {
		t.Fatalf("expected LL1 step limit inconclusive, got %+v", tr)
	}
	if tr := parseLL1WithLimits(gLL, rLL, toks, grammar.TraceLimits{MaxSteps: 100, MaxStackDepth: 3, MaxTraceSymbols: 10000}); tr.Status != grammar.TraceInconclusive || !strings.Contains(tr.Error, "栈深度") {
		t.Fatalf("expected LL1 stack limit inconclusive, got %+v", tr)
	}
	if tr := parseLL1WithLimits(gLL, rLL, toks, grammar.TraceLimits{MaxSteps: 100, MaxStackDepth: 100, MaxTraceSymbols: 25}); tr.Status != grammar.TraceInconclusive || !strings.Contains(tr.Error, "轨迹规模") {
		t.Fatalf("expected LL1 trace size limit inconclusive, got %+v", tr)
	} else if tr.TotalRecordedSymbols() > 25 {
		t.Fatalf("expected truncated terminal snapshot to stay within MaxTraceSymbols=25, got %d", tr.TotalRecordedSymbols())
	}

	// Operator 步数限制
	gOp := mustGrammar(t, exprOP)
	rOp := Operator(gOp)
	if tr := parseOperatorWithLimits(gOp, rOp, mustTokens(t, gOp, "id + id * id"), grammar.TraceLimits{MaxSteps: 3, MaxStackDepth: 100, MaxTraceSymbols: 10000}); tr.Status != grammar.TraceInconclusive || !strings.Contains(tr.Error, "步数上限") {
		t.Fatalf("expected Operator step limit inconclusive, got %+v", tr)
	}

	// LR(0) 步数限制与栈深度限制
	gLR := mustGrammar(t, "S -> C C\nC -> c C | d")
	rLR := LR0(gLR)
	lrToks := mustTokens(t, gLR, "c c d c d")
	if tr := parseLR0WithLimits(rLR, lrToks, grammar.TraceLimits{MaxSteps: 3, MaxStackDepth: 100, MaxTraceSymbols: 10000}); tr.Status != grammar.TraceInconclusive || !strings.Contains(tr.Error, "步数上限") {
		t.Fatalf("expected LR0 step limit inconclusive, got %+v", tr)
	}
	if tr := parseLR0WithLimits(rLR, lrToks, grammar.TraceLimits{MaxSteps: 100, MaxStackDepth: 4, MaxTraceSymbols: 10000}); tr.Status != grammar.TraceInconclusive || !strings.Contains(tr.Error, "栈深度") {
		t.Fatalf("expected LR0 stack limit inconclusive, got %+v", tr)
	}
}

// TestB5StepMetadataSemantics 验证三大分析器的结构化 StepMeta 字段与快照时间语义（动作前状态）。
func TestB5StepMetadataSemantics(t *testing.T) {
	// 1. LL(1)
	gLL := mustGrammar(t, exprLL)
	rLL := LL1(gLL)
	trLL := ParseLL1(gLL, rLL, mustTokens(t, gLL, "id + id"))
	if trLL.Status != grammar.TraceAccepted || len(trLL.Steps) == 0 {
		t.Fatalf("expected accepted LL1 trace, got %+v", trLL)
	}
	firstStep := trLL.Steps[0]
	if firstStep.Meta == nil || firstStep.Meta.Kind != "expand" || firstStep.Meta.Nonterminal != "E" || firstStep.Meta.Terminal != "id" || firstStep.Meta.Production == nil || *firstStep.Meta.Production != 0 {
		t.Fatalf("unexpected LL1 step 1 meta: %+v", firstStep.Meta)
	}
	// 验证动作前快照语义：step 1 的栈顶必须是 E，尚未展开为 T E'
	if firstStep.Stack[len(firstStep.Stack)-1] != "E" {
		t.Fatalf("expected pre-action stack top E, got %v", firstStep.Stack)
	}

	// 2. Operator
	gOp := mustGrammar(t, exprOP)
	rOp := Operator(gOp)
	trOp := ParseOperator(gOp, rOp, mustTokens(t, gOp, "id + id"))
	if trOp.Status != grammar.TraceAccepted {
		t.Fatalf("expected accepted operator trace, got %+v", trOp)
	}
	var sawShift, sawReduce bool
	for _, s := range trOp.Steps {
		if s.Meta == nil {
			t.Fatalf("operator step %d missing meta", s.Number)
		}
		if s.Meta.Kind == "shift" && s.Meta.LeftTerminal == "#" && s.Meta.RightTerminal == "id" && s.Meta.Relation == "<" {
			sawShift = true
		}
		if s.Meta.Kind == "reduce" && s.Meta.Relation == ">" && s.Meta.HandleStart != nil && len(s.Meta.Handle) > 0 && len(s.Meta.ReducedTo) > 0 {
			sawReduce = true
		}
	}
	if !sawShift || !sawReduce {
		t.Fatalf("expected structured shift and reduce meta in operator trace (shift=%v reduce=%v)", sawShift, sawReduce)
	}

	// 3. LR(0)
	gLR := mustGrammar(t, "S -> C C\nC -> c C | d")
	rLR := LR0(gLR)
	trLR := ParseLR0(rLR, mustTokens(t, gLR, "c d d"))
	if trLR.Status != grammar.TraceAccepted {
		t.Fatalf("expected accepted LR0 trace, got %+v", trLR)
	}
	var sawLRShift, sawLRReduce, sawLRAccept bool
	for _, s := range trLR.Steps {
		if s.Meta == nil {
			t.Fatalf("LR0 step %d missing meta", s.Number)
		}
		switch s.Meta.Kind {
		case "shift":
			if s.Meta.State != nil && s.Meta.NextState != nil && s.Meta.TransitionSymbol == s.Meta.Terminal && strings.HasPrefix(s.Meta.ActionCode, "s") {
				sawLRShift = true
			}
		case "reduce":
			if s.Meta.State != nil && s.Meta.GotoFromState != nil && s.Meta.NextState != nil && s.Meta.Production != nil && s.Meta.TransitionSymbol == s.Meta.Nonterminal && strings.HasPrefix(s.Meta.ActionCode, "r") {
				sawLRReduce = true
			}
		case "accept":
			if s.Meta.State != nil && s.Meta.ActionCode == "acc" {
				sawLRAccept = true
			}
		}
	}
	if !sawLRShift || !sawLRReduce || !sawLRAccept {
		t.Fatalf("missing structured LR0 meta (shift=%v reduce=%v accept=%v)", sawLRShift, sawLRReduce, sawLRAccept)
	}
}

// TestB2ExactLL1Sets 验证经典表达式文法的完整 FIRST、FOLLOW、SELECT 集合与手算完全一致。
func TestB2ExactLL1Sets(t *testing.T) {
	g := mustGrammar(t, exprLL)
	r := LL1(g)
	if !r.IsLL1 {
		t.Fatalf("expected exprLL to be LL(1), conflicts=%v", r.Conflicts)
	}

	// FIRST 完整集合
	assertExactSet(t, "FIRST(E)", r.First["E"], "(", "id")
	assertExactSet(t, "FIRST(E')", r.First["E'"], "+", grammar.Epsilon)
	assertExactSet(t, "FIRST(T)", r.First["T"], "(", "id")
	assertExactSet(t, "FIRST(T')", r.First["T'"], "*", grammar.Epsilon)
	assertExactSet(t, "FIRST(F)", r.First["F"], "(", "id")

	// FOLLOW 完整集合
	assertExactSet(t, "FOLLOW(E)", r.Follow["E"], ")", grammar.End)
	assertExactSet(t, "FOLLOW(E')", r.Follow["E'"], ")", grammar.End)
	assertExactSet(t, "FOLLOW(T)", r.Follow["T"], "+", ")", grammar.End)
	assertExactSet(t, "FOLLOW(T')", r.Follow["T'"], "+", ")", grammar.End)
	assertExactSet(t, "FOLLOW(F)", r.Follow["F"], "*", "+", ")", grammar.End)

	// SELECT 完整集合（按产生式顺序 0..7）
	wantSelect := [][]string{
		{"(", "id"},             // 0: E -> T E'
		{"+"},                   // 1: E' -> + T E'
		{")", grammar.End},      // 2: E' -> ε
		{"(", "id"},             // 3: T -> F T'
		{"*"},                   // 4: T' -> * F T'
		{"+", ")", grammar.End}, // 5: T' -> ε
		{"("},                   // 6: F -> ( E )
		{"id"},                  // 7: F -> id
	}
	if len(r.Select) != len(wantSelect) {
		t.Fatalf("expected %d SELECT sets, got %d", len(wantSelect), len(r.Select))
	}
	for i, want := range wantSelect {
		assertExactSet(t, fmt.Sprintf("SELECT[%d](%s)", i, g.Productions[i].String()), r.Select[i], want...)
	}
}

// TestB2ExactOperatorSetsAndHandleReduction 验证算符优先完整 FIRSTVT/LASTVT 与句柄归约候选。
func TestB2ExactOperatorSetsAndHandleReduction(t *testing.T) {
	g := mustGrammar(t, exprOP)
	r := Operator(g)
	if !r.Valid {
		t.Fatalf("expected valid operator grammar, errors=%v conflicts=%v", r.Errors, r.Conflicts)
	}
	assertExactSet(t, "FIRSTVT(E)", r.FirstVT["E"], "+", "*", "(", "id")
	assertExactSet(t, "FIRSTVT(T)", r.FirstVT["T"], "*", "(", "id")
	assertExactSet(t, "FIRSTVT(F)", r.FirstVT["F"], "(", "id")
	assertExactSet(t, "LASTVT(E)", r.LastVT["E"], "+", "*", ")", "id")
	assertExactSet(t, "LASTVT(T)", r.LastVT["T"], "*", ")", "id")
	assertExactSet(t, "LASTVT(F)", r.LastVT["F"], ")", "id")

	tr := ParseOperator(g, r, mustTokens(t, g, "id + id * id"))
	if tr.Status != grammar.TraceAccepted {
		t.Fatalf("expected accepted, got %+v", tr)
	}
	// 验证关键归约步骤：id -> {E,F,T}，* -> {E,T}，+ -> {E}
	var actions []string
	for _, s := range tr.Steps {
		if strings.HasPrefix(s.Action, "归约至 ") {
			actions = append(actions, s.Action)
		}
	}
	wantActions := []string{
		"归约至 {E,F,T}",
		"归约至 {E,F,T}",
		"归约至 {E,F,T}",
		"归约至 {E,T}",
		"归约至 {E}",
	}
	if !reflect.DeepEqual(actions, wantActions) {
		t.Fatalf("unexpected handle reduction sequence:\ngot:  %v\nwant: %v", actions, wantActions)
	}
}

// TestB2ExactLR0Automaton 验证经典文法 S -> C C; C -> c C | d 的完整 LR(0) 项目集与状态转移。
func TestB2ExactLR0Automaton(t *testing.T) {
	g := mustGrammar(t, "S -> C C\nC -> c C | d")
	r := LR0(g)
	if !r.Valid {
		t.Fatalf("expected valid LR(0), conflicts=%v", r.Conflicts)
	}
	// 增广产生式: 0: S' -> S, 1: S -> C C, 2: C -> c C, 3: C -> d
	wantStates := map[string]bool{
		"0:0;1:0;2:0;3:0;": true, // I0: S'->·S, S->·CC, C->·cC, C->·d
		"0:1;":             true, // S'->S·
		"1:1;2:0;3:0;":     true, // S->C·C, C->·cC, C->·d
		"1:2;":             true, // S->CC·
		"2:0;2:1;3:0;":     true, // C->c·C, C->·cC, C->·d
		"2:2;":             true, // C->cC·
		"3:1;":             true, // C->d·
	}
	if len(r.States) != len(wantStates) {
		t.Fatalf("expected %d states, got %d", len(wantStates), len(r.States))
	}
	keyByID := make([]string, len(r.States))
	for i, st := range r.States {
		k := itemKey(st)
		keyByID[i] = k
		if !wantStates[k] {
			t.Errorf("unexpected LR(0) state %d: %s", i, k)
		}
	}

	// 验证所有转移边（以状态内容签名而非依赖特定编号顺序）
	wantEdges := map[string]bool{
		"0:0;1:0;2:0;3:0; --S--> 0:1;":         true,
		"0:0;1:0;2:0;3:0; --C--> 1:1;2:0;3:0;": true,
		"0:0;1:0;2:0;3:0; --c--> 2:0;2:1;3:0;": true,
		"0:0;1:0;2:0;3:0; --d--> 3:1;":         true,
		"1:1;2:0;3:0; --C--> 1:2;":             true,
		"1:1;2:0;3:0; --c--> 2:0;2:1;3:0;":     true,
		"1:1;2:0;3:0; --d--> 3:1;":             true,
		"2:0;2:1;3:0; --C--> 2:2;":             true,
		"2:0;2:1;3:0; --c--> 2:0;2:1;3:0;":     true,
		"2:0;2:1;3:0; --d--> 3:1;":             true,
	}
	if len(r.Transitions) != len(wantEdges) {
		t.Fatalf("expected %d transitions, got %d", len(wantEdges), len(r.Transitions))
	}
	for _, edge := range r.Transitions {
		sig := fmt.Sprintf("%s --%s--> %s", keyByID[edge.From], edge.Symbol, keyByID[edge.To])
		if !wantEdges[sig] {
			t.Errorf("unexpected transition: %s", sig)
		}
	}
}

// TestB2BoundedLanguagePreservation 使用有界语言枚举比较直接左递归消除、间接左递归消除、多级左公因子提取前后的短串集合。
func TestB2BoundedLanguagePreservation(t *testing.T) {
	cases := []struct {
		name      string
		grammar   string
		transform func(grammar.Grammar) TransformResult
		maxLen    int
		maxSteps  int
	}{
		{
			name:      "direct left recursion",
			grammar:   "E -> E + T | T\nT -> id",
			transform: EliminateLeftRecursion,
			maxLen:    5,
			maxSteps:  10,
		},
		{
			name:      "indirect left recursion",
			grammar:   "S -> A a | b\nA -> A c | S d | ε",
			transform: EliminateLeftRecursion,
			maxLen:    4,
			maxSteps:  10,
		},
		{
			name:      "multi-level left factoring with empty suffix",
			grammar:   "S -> a b c | a b d | a e | a",
			transform: Factor,
			maxLen:    4,
			maxSteps:  6,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			orig := mustGrammar(t, tc.grammar)
			res := tc.transform(orig)
			if res.Error != "" {
				t.Fatalf("transform failed: %s", res.Error)
			}
			// 过滤到相同最大长度的终结符串集合进行比较
			before := boundedLanguage(orig, tc.maxLen, tc.maxSteps)
			after := boundedLanguage(res.Grammar, tc.maxLen, tc.maxSteps+4)
			if len(before) == 0 {
				t.Fatalf("bounded enumeration produced empty set for original grammar")
			}
			// 对比所有长度 <= tc.maxLen-1 的短串（预留步数余量避免深度截断差异）
			checkLen := tc.maxLen - 1
			if checkLen < 3 {
				checkLen = tc.maxLen
			}
			filterShort := func(m map[string]bool) []string {
				out := []string{}
				for s := range m {
					if s == "" || len(strings.Fields(s)) <= checkLen {
						out = append(out, s)
					}
				}
				sort.Strings(out)
				return out
			}
			bShort := filterShort(before)
			aShort := filterShort(after)
			if !reflect.DeepEqual(bShort, aShort) {
				t.Fatalf("short language mismatch (len<=%d):\nbefore=%v\nafter =%v", checkLen, bShort, aShort)
			}
		})
	}
}
