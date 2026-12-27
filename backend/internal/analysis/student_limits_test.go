package analysis

import (
	"testing"

	"github.com/Dailen233/compiler-analysis-tool/backend/internal/grammar"
)

// [DEF-05] 模拟仅允许一步的分析，验证三种分析器在终止时遵守资源上限。
func TestStudentTerminalSnapshotLimits(t *testing.T) {
	g, err := grammar.Parse("S -> a a")
	if err != nil {
		t.Fatal(err)
	}

	tokens := []string{"a", "a"}

	cases := []struct {
		name        string
		run         func(grammar.TraceLimits) grammar.Trace
		stackLimit  int
		symbolLimit int
	}{
		{"LL1", func(l grammar.TraceLimits) grammar.Trace {
			return parseLL1WithLimits(g, LL1(g), tokens, l)
		}, 2, 5},
		{"Operator", func(l grammar.TraceLimits) grammar.Trace {
			return parseOperatorWithLimits(g, Operator(g), tokens, l)
		}, 1, 4},
		{"LR0", func(l grammar.TraceLimits) grammar.Trace {
			return parseLR0WithLimits(LR0(g), tokens, l)
		}, 1, 4},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			limits := grammar.TraceLimits{
				MaxSteps:        1,
				MaxStackDepth:   tc.stackLimit,
				MaxTraceSymbols: tc.symbolLimit,
			}

			tr := tc.run(limits)

			t.Logf("累计符号数: %d, 上限: %d",
				tr.TotalRecordedSymbols(), limits.MaxTraceSymbols)

			if tr.Status != grammar.TraceInconclusive {
				t.Fatal("超限时应返回 inconclusive")
			}

			if tr.TotalRecordedSymbols() > limits.MaxTraceSymbols {
				t.Error("终止快照导致累计符号数量超限")
			}

			for _, step := range tr.Steps {
				if len(step.Stack) > limits.MaxStackDepth {
					t.Errorf("第 %d 步栈深度超限", step.Number)
				}
			}
		})
	}
}
