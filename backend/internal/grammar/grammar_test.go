package grammar

import (
	"strings"
	"testing"
)

func TestParseAndValidation(t *testing.T) {
	g, err := Parse("E → E + T | T\nT -> id\n")
	if err != nil {
		t.Fatalf("unexpected parse error: %v", err)
	}
	if g.Start != "E" {
		t.Fatalf("expected start E, got %q", g.Start)
	}
	if len(g.Nonterminals) != 2 || len(g.Terminals) != 2 || len(g.Productions) != 3 {
		t.Fatalf("unexpected grammar: %+v", g)
	}
	if got := (Production{Left: "A", Right: nil}).String(); got != "A -> ε" {
		t.Fatalf("unexpected epsilon string: %q", got)
	}

	invalid := []string{
		"",
		"   \n\t ",
		"S",
		"S ->",
		"S -> a |",
		"S -> a ε",
		"S -> #",
		"ε -> a",
		"# -> a",
		"A B -> a",
		"A|B -> a",
		"A -> B -> C",
	}
	for _, text := range invalid {
		if _, err := Parse(text); err == nil {
			t.Errorf("expected parse error for %q", text)
		}
	}
}

func TestTokens(t *testing.T) {
	g, err := Parse("S -> a b | c")
	if err != nil {
		t.Fatal(err)
	}
	toks, err := g.Tokens("ab")
	if err != nil || len(toks) != 2 || toks[0] != "a" || toks[1] != "b" {
		t.Fatalf("expected compact single-char tokens [a b], got %v, err=%v", toks, err)
	}
	toks, err = g.Tokens("")
	if err != nil || len(toks) != 0 {
		t.Fatalf("expected empty tokens, got %v, err=%v", toks, err)
	}
	if _, err := g.Tokens("bad"); err == nil {
		t.Fatal("expected error for unknown terminal")
	}
}

func TestValidateLimits(t *testing.T) {
	var b strings.Builder
	b.WriteString("S -> ")
	for i := 0; i < 5; i++ {
		if i > 0 {
			b.WriteString(" | ")
		}
		b.WriteString("t" + string(rune('a'+i)))
	}
	g, err := Parse(b.String())
	if err != nil {
		t.Fatal(err)
	}
	if err := g.ValidateLimits(Limits{MaxProductions: 3, MaxNonterminals: 10, MaxTerminals: 10}); err == nil {
		t.Fatal("expected max productions limit error")
	}
	if err := g.ValidateLimits(DefaultLimits()); err != nil {
		t.Fatalf("unexpected limit error: %v", err)
	}

	longRHS, err := Parse("S -> a b c d e")
	if err != nil {
		t.Fatal(err)
	}
	if err := longRHS.ValidateLimits(Limits{MaxRightLength: 3}); err == nil || !strings.Contains(err.Error(), "右部长度") {
		t.Fatalf("expected max right length error, got %v", err)
	}
	if err := longRHS.ValidateLimits(Limits{MaxTotalSymbols: 4}); err == nil || !strings.Contains(err.Error(), "总符号数") {
		t.Fatalf("expected max total symbols error, got %v", err)
	}
}

func TestTraceTerminalSnapshotRespectsLimits(t *testing.T) {
	// 1. 轨迹符号上限触发时，终止快照必须按剩余预算截断，不越界
	tr := Trace{Steps: []Step{}}
	limits := TraceLimits{MaxSteps: 100, MaxStackDepth: 10, MaxTraceSymbols: 10}
	tr.Add([]string{"#", "E", "T"}, []string{"a", "b", "c", "#"}, "step1") // 7 symbols
	if tr.CheckLimits([]string{"#", "E", "T", "F"}, []string{"a", "b", "c", "#"}, limits) {
		t.Fatal("expected CheckLimits to trigger on trace symbol budget")
	}
	if tr.Status != TraceInconclusive {
		t.Fatalf("expected inconclusive status, got %q", tr.Status)
	}
	if tr.TotalRecordedSymbols() > limits.MaxTraceSymbols {
		t.Fatalf("terminal snapshot exceeded MaxTraceSymbols: got %d > %d", tr.TotalRecordedSymbols(), limits.MaxTraceSymbols)
	}

	// 2. 栈深度上限触发时，终止快照中的 stack 长度不得超过 MaxStackDepth
	tr2 := Trace{Steps: []Step{}}
	limits2 := TraceLimits{MaxSteps: 100, MaxStackDepth: 3, MaxTraceSymbols: 100}
	if tr2.CheckLimits([]string{"#", "A", "B", "C", "D"}, []string{"a", "#"}, limits2) {
		t.Fatal("expected CheckLimits to trigger on stack depth")
	}
	last := tr2.Steps[len(tr2.Steps)-1]
	if len(last.Stack) > limits2.MaxStackDepth {
		t.Fatalf("terminal snapshot stack exceeded MaxStackDepth: got %d > %d", len(last.Stack), limits2.MaxStackDepth)
	}
	if last.Stack[len(last.Stack)-1] != "..." {
		t.Fatalf("expected truncation marker '...' in terminal stack, got %v", last.Stack)
	}
}
