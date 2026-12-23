package analysis

import (
	"fmt"
	"strings"
	"testing"

	"github.com/Dailen233/compiler-analysis-tool/backend/internal/grammar"
)

// TestAuditLL1MultiLevelNullable 审计多级可空非终结符的 FIRST/FOLLOW/SELECT 与分析过程。
func TestAuditLL1MultiLevelNullable(t *testing.T) {
	g := mustGrammar(t, `
S -> A B C d
A -> B | a | ε
B -> C | b | ε
C -> c | ε
`)
	r := LL1(g)
	for _, nt := range []string{"A", "B", "C"} {
		if !r.First[nt][grammar.Epsilon] {
			t.Errorf("expected %s to be nullable, FIRST=%v", nt, r.First[nt])
		}
	}
	if !r.First["S"]["a"] || !r.First["S"]["b"] || !r.First["S"]["c"] || !r.First["S"]["d"] {
		t.Errorf("unexpected FIRST(S): %v", r.First["S"])
	}
	if r.First["S"][grammar.Epsilon] {
		t.Errorf("S should not be nullable due to trailing terminal d")
	}
	if !r.Follow["A"]["b"] || !r.Follow["A"]["c"] || !r.Follow["A"]["d"] {
		t.Errorf("unexpected FOLLOW(A): %v", r.Follow["A"])
	}
	if r.IsLL1 {
		t.Fatalf("grammar with A -> B | ε and B -> ε should have LL(1) conflicts, got IsLL1=true")
	}
}

// TestAuditLL1FirstFollowConflict 审计 FIRST/FOLLOW 冲突场景（悬空 else 简化模型）。
func TestAuditLL1FirstFollowConflict(t *testing.T) {
	g := mustGrammar(t, `
S -> i E t S S' | a
S' -> e S | ε
E -> b
`)
	r := LL1(g)
	if r.IsLL1 {
		t.Fatalf("dangling-else grammar must not be LL(1)")
	}
	if len(r.Table["S'"]["e"]) != 2 {
		t.Fatalf("expected FIRST/FOLLOW conflict on M[S', e], got %v", r.Table["S'"]["e"])
	}
}

// TestAuditLL1UnproductiveLeftRecursion 审计缺陷 DEF-01：
// 纯左递归且无终结符出口的文法（如 S -> S a）FIRST 为空，原实现将其误判为 IsLL1=true。
func TestAuditLL1UnproductiveLeftRecursion(t *testing.T) {
	g := mustGrammar(t, "S -> S a")
	r := LL1(g)
	if r.IsLL1 {
		t.Fatalf("DEF-01: left-recursive grammar 'S -> S a' must not be reported as LL(1); conflicts=%v", r.Conflicts)
	}
}

// TestAuditIndirectLeftRecursion 审计标准间接左递归与可空前缀左递归边界。
func TestAuditIndirectLeftRecursion(t *testing.T) {
	// 标准可处理间接左递归
	g1 := mustGrammar(t, `
S -> A a | b
A -> A c | S d | ε
`)
	res1 := EliminateLeftRecursion(g1)
	if res1.Error != "" {
		t.Fatalf("expected standard indirect left recursion to succeed, got error: %s", res1.Error)
	}
	if rem := LeftRecursive(res1.Grammar); len(rem) != 0 {
		t.Fatalf("left recursion still present after elimination: %v", rem)
	}

	// 可通过有序替换处理的可空候选间接左递归（A 位于 B 之前，展开后转为直接左递归）
	g2 := mustGrammar(t, `
S -> A a
A -> B | ε
B -> S b | c
`)
	res2 := EliminateLeftRecursion(g2)
	if res2.Error != "" {
		t.Fatalf("expected ordered substitution to resolve g2, got error: %s", res2.Error)
	}
	if rem := LeftRecursive(res2.Grammar); len(rem) != 0 {
		t.Fatalf("left recursion still present after resolving g2: %v", rem)
	}

	// 不可处理的可空前缀左递归：S -> A S a | b; A -> ε，应明确报错而非静默输出错误结果
	g3 := mustGrammar(t, `
S -> A S a | b
A -> ε
`)
	res3 := EliminateLeftRecursion(g3)
	if res3.Error == "" {
		t.Fatalf("expected error for nullable-prefix left recursion, got none")
	}
}

// TestAuditLeftRecursionSelfLoop 审计缺陷 DEF-02：
// 自环产生式 A -> A | a 被静默丢弃且未在 Steps 中记录改写过程。
func TestAuditLeftRecursionSelfLoop(t *testing.T) {
	g := mustGrammar(t, "A -> A | a")
	res := EliminateLeftRecursion(g)
	if res.Error != "" {
		t.Fatalf("unexpected error: %s", res.Error)
	}
	if len(res.Grammar.Productions) != 1 || res.Grammar.Productions[0].String() != "A -> a" {
		t.Fatalf("unexpected grammar after self-loop removal: %+v", res.Grammar.Productions)
	}
	if len(res.Steps) == 0 {
		t.Fatalf("DEF-02: removing self-loop production A -> A should be recorded in transformation steps")
	}
}

// TestAuditLeftRecursionExpansionExplosion 审计缺陷 DEF-03（B2-1 调整说明）：
// B1 原用例为无左递归的 14 层链式文法（原始证据保留在 private/evidence/audit_before_fix.log）。
// B2-1 优化后，无左递归文法直接短路返回；此处在底部增加 A13 -> A0 z | w 构成真实间接左递归回路，
// 验证真正存在左递归且触发展开上限时仍能及时中止并报错。
func TestAuditLeftRecursionExpansionExplosion(t *testing.T) {
	var b strings.Builder
	const depth = 14
	for i := 0; i < depth; i++ {
		if i < depth-1 {
			fmt.Fprintf(&b, "A%d -> A%d x%d | A%d y%d\n", i, i+1, i, i+1, i)
		} else {
			fmt.Fprintf(&b, "A%d -> A0 z | w\n", i)
		}
	}
	// 反向排列触发 ordered substitution 逐层展开：A13 先，A0 最后
	lines := strings.Split(strings.TrimSpace(b.String()), "\n")
	for i, j := 0, len(lines)-1; i < j; i, j = i+1, j-1 {
		lines[i], lines[j] = lines[j], lines[i]
	}
	g := mustGrammar(t, strings.Join(lines, "\n"))
	if lr := LeftRecursive(g); len(lr) != depth {
		t.Fatalf("expected all %d nonterminals to be left-recursive, got %d", depth, len(lr))
	}
	res := EliminateLeftRecursion(g)
	if res.Error == "" {
		t.Fatalf("DEF-03: expected expansion limit error for left-recursive exponential blowup, but succeeded with %d productions", len(res.Grammar.Productions))
	}
}

// TestAuditMultiLevelLeftFactoring 审计多级左公因子提取及空后缀保留。
func TestAuditMultiLevelLeftFactoring(t *testing.T) {
	g := mustGrammar(t, "S -> a b c | a b d | a e | a")
	res := Factor(g)
	if res.Error != "" || !res.LeftFactored {
		t.Fatalf("expected successful multi-level factoring, got %+v", res)
	}
	ll := LL1(res.Grammar)
	if !ll.IsLL1 {
		t.Fatalf("expected factored grammar to be LL(1), conflicts=%v, prods=%v", ll.Conflicts, res.Grammar.Productions)
	}
	for _, tc := range []struct {
		input string
		want  bool
	}{
		{"a b c", true},
		{"a b d", true},
		{"a e", true},
		{"a", true},
		{"a b", false},
	} {
		tr := ParseLL1(res.Grammar, ll, mustTokens(t, res.Grammar, tc.input))
		if tr.Accepted != tc.want {
			t.Errorf("input %q: got %v, want %v (err=%s)", tc.input, tr.Accepted, tc.want, tr.Error)
		}
	}
}

// TestAuditOperatorListGrammar 审计算符优先分析对经典括号列表文法的句柄归约。
func TestAuditOperatorListGrammar(t *testing.T) {
	g := mustGrammar(t, `
S -> ( L ) | a
L -> L , S | S
`)
	r := Operator(g)
	if !r.Valid {
		t.Fatalf("expected valid operator precedence grammar, errors=%v conflicts=%v", r.Errors, r.Conflicts)
	}
	for _, tc := range []struct {
		input string
		want  bool
	}{
		{"a", true},
		{"( a )", true},
		{"( a , a )", true},
		{"( a , ( a , a ) )", true},
		{"( a , )", false},
		{"( a a )", false},
		{"", false},
	} {
		tr := ParseOperator(g, r, mustTokens(t, g, tc.input))
		if tr.Accepted != tc.want {
			t.Errorf("input %q: got %v, want %v (err=%s)", tc.input, tr.Accepted, tc.want, tr.Error)
		}
	}
}

// TestAuditOperatorConflictGrammar 审计二义性算符文法的优先关系冲突检测。
func TestAuditOperatorConflictGrammar(t *testing.T) {
	g := mustGrammar(t, "E -> E + E | id")
	r := Operator(g)
	if r.Valid || len(r.Conflicts) == 0 {
		t.Fatalf("expected operator precedence conflict on '+', got %+v", r)
	}
}

// TestAuditLR0ConflictsAndDeduplication 审计 LR(0) 状态去重、归约/归约冲突、增广符号命名及空产生式。
func TestAuditLR0ConflictsAndDeduplication(t *testing.T) {
	// 归约/归约冲突
	gRR := mustGrammar(t, `
S -> A | B
A -> a
B -> a
`)
	rRR := LR0(gRR)
	if rRR.Valid || len(rRR.Conflicts) == 0 {
		t.Fatalf("expected reduce/reduce conflict, got %+v", rRR)
	}

	// 增广符号命名冲突：文法已包含 S'
	gPrime := mustGrammar(t, `
S -> S'
S' -> a
`)
	rPrime := LR0(gPrime)
	if rPrime.Augmented[0].Left != "S''" {
		t.Fatalf("expected augmented start symbol S'', got %q", rPrime.Augmented[0].Left)
	}

	// 空产生式 S -> ε
	gEps := mustGrammar(t, "S -> ε")
	rEps := LR0(gEps)
	if !rEps.Valid {
		t.Fatalf("expected S -> ε to be valid LR(0), conflicts=%v", rEps.Conflicts)
	}
	if !ParseLR0(rEps, nil).Accepted {
		t.Fatalf("expected LR(0) to accept empty input for S -> ε")
	}
}

// TestAuditLR0CyclicUnitReductionConflict 审计环状单元产生式在 LR(0) 中触发归约/归约冲突并安全拒绝确定性分析。
// 注：B1 中该测试曾尝试测试步数上限并被 SKIP；B2-4 确认该文法在构表期必然产生 ACTION[3,*] 的 r1/r3 归约冲突，
// 故此处直接断言冲突拒绝与 inconclusive 状态，步数/栈/轨迹上限另见 b2_audit_test.go 中的可控上限测试。
func TestAuditLR0CyclicUnitReductionConflict(t *testing.T) {
	g := mustGrammar(t, `
S -> A
A -> B
B -> A | a
`)
	r := LR0(g)
	if r.Valid || len(r.Conflicts) == 0 {
		t.Fatalf("expected cyclic unit grammar to have LR(0) reduce/reduce conflicts, got valid=%v conflicts=%v", r.Valid, r.Conflicts)
	}
	tr := ParseLR0(r, mustTokens(t, g, "a"))
	if tr.Status != grammar.TraceInconclusive || tr.Accepted {
		t.Fatalf("expected inconclusive trace for conflicted LR(0) table, got status=%q accepted=%v err=%q", tr.Status, tr.Accepted, tr.Error)
	}
}
