package analysis

import (
	"testing"

	"github.com/Dailen233/compiler-analysis-tool/backend/internal/grammar"
)

func mustGrammar(t *testing.T, text string) grammar.Grammar {
	t.Helper()
	g, err := grammar.Parse(text)
	if err != nil {
		t.Fatal(err)
	}
	return g
}

func mustTokens(t *testing.T, g grammar.Grammar, s string) []string {
	t.Helper()
	v, err := g.Tokens(s)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

const exprLL = `E -> T E'
E' -> + T E' | ε
T -> F T'
T' -> * F T' | ε
F -> ( E ) | id`

const exprOP = `E -> E + T | T
T -> T * F | F
F -> ( E ) | id`

func TestLL1Expression(t *testing.T) {
	g := mustGrammar(t, exprLL)
	r := LL1(g)
	if !r.IsLL1 || !r.First["E"]["id"] || !r.First["E"]["("] || !r.Follow["E"][grammar.End] || !r.First["E'"][grammar.Epsilon] {
		t.Fatalf("unexpected sets: %+v", r)
	}
	for _, tc := range []struct {
		input string
		want  bool
	}{
		{"id + id * id", true},
		{"( id + id )", true},
		{"id + * id", false},
		{"", false},
	} {
		tr := ParseLL1(g, r, mustTokens(t, g, tc.input))
		if tr.Accepted != tc.want {
			t.Errorf("%q: got %v, error %s", tc.input, tr.Accepted, tr.Error)
		}
	}
}

func TestLL1Empty(t *testing.T) {
	g := mustGrammar(t, "S -> A B\nA -> a | ε\nB -> b | ε")
	r := LL1(g)
	if !r.First["S"][grammar.Epsilon] || !r.Follow["A"]["b"] || !r.Follow["A"][grammar.End] {
		t.Fatal(r)
	}
	if !ParseLL1(g, r, nil).Accepted {
		t.Fatal("empty string must be accepted")
	}
}

func TestLL1Conflict(t *testing.T) {
	r := LL1(mustGrammar(t, "S -> a A | a B\nA -> b\nB -> c"))
	if r.IsLL1 || len(r.Table["S"]["a"]) != 2 {
		t.Fatal(r)
	}
}

func TestOperatorExpression(t *testing.T) {
	g := mustGrammar(t, exprOP)
	r := Operator(g)
	if !r.Valid || !r.FirstVT["E"]["+"] || !r.LastVT["E"]["*"] {
		t.Fatal(r)
	}
	for _, tc := range []struct {
		input string
		want  bool
	}{
		{"id + id * id", true},
		{"( id + id )", true},
		{"id + * id", false},
		{"id id", false},
		{"", false},
	} {
		tr := ParseOperator(g, r, mustTokens(t, g, tc.input))
		if tr.Accepted != tc.want {
			t.Errorf("%q: got %v, error %s", tc.input, tr.Accepted, tr.Error)
		}
	}
}

func TestOperatorRejectGrammar(t *testing.T) {
	r := Operator(mustGrammar(t, "S -> A A\nA -> a | ε"))
	if r.Valid || len(r.Errors) == 0 {
		t.Fatal(r)
	}
}

func TestLR0(t *testing.T) {
	g := mustGrammar(t, "S -> C C\nC -> c C | d")
	r := LR0(g)
	if !r.Valid || len(r.States) != 7 {
		t.Fatalf("states=%d, conflicts=%v", len(r.States), r.Conflicts)
	}
	for _, tc := range []struct {
		input string
		want  bool
	}{
		{"c d d", true},
		{"d d", true},
		{"c d", false},
		{"", false},
	} {
		tr := ParseLR0(r, mustTokens(t, g, tc.input))
		if tr.Accepted != tc.want {
			t.Errorf("%q: got %v, error %s", tc.input, tr.Accepted, tr.Error)
		}
	}
}

func TestLR0Conflict(t *testing.T) {
	r := LR0(mustGrammar(t, exprOP))
	if r.Valid || len(r.Conflicts) == 0 {
		t.Fatal("expression grammar should have LR(0) conflicts")
	}
}

func TestTransform(t *testing.T) {
	g := mustGrammar(t, "E -> E + T | T\nT -> id")
	transformed := EliminateLeftRecursion(g)
	if transformed.Error != "" || len(LeftRecursive(transformed.Grammar)) != 0 || !LL1(transformed.Grammar).IsLL1 {
		t.Fatal(transformed)
	}
	factor := Factor(mustGrammar(t, "S -> a b | a c"))
	if factor.Error != "" || !factor.LeftFactored || !LL1(factor.Grammar).IsLL1 {
		t.Fatal(factor)
	}
}

func TestValidation(t *testing.T) {
	for _, text := range []string{"", "S", "S ->", "S -> a ε", "S -> #"} {
		if _, err := grammar.Parse(text); err == nil {
			t.Errorf("expected error: %q", text)
		}
	}
	g := mustGrammar(t, "S -> a")
	if _, err := g.Tokens("bad"); err == nil {
		t.Fatal("unknown input should fail")
	}
}
