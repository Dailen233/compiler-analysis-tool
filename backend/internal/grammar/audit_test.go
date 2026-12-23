package grammar

import (
	"strings"
	"testing"
)

// TestAuditTokensEmptyTerminals 审计缺陷 DEF-04：
// 当文法不含终结符（如 S -> ε）时，输入多字符非法串 "abc" 不应被误拆分为单字符并报未知终结符 "a"。
func TestAuditTokensEmptyTerminals(t *testing.T) {
	g, err := Parse("S -> ε")
	if err != nil {
		t.Fatal(err)
	}
	_, err = g.Tokens("abc")
	if err == nil {
		t.Fatal("expected error for unknown token 'abc'")
	}
	if !strings.Contains(err.Error(), `"abc"`) {
		t.Fatalf("DEF-04: expected error to reference original token \"abc\", got: %v", err)
	}
}
