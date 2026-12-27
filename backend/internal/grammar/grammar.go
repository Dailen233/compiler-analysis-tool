package grammar

import (
	"fmt"
	"sort"
	"strings"
	"unicode/utf8"
)

const (
	// Epsilon 表示空产生式符号。
	Epsilon = "ε"
	// End 表示输入结束与栈底标记。
	End = "#"
)

// TraceStatus 表示语法分析轨迹的最终结论分类。
type TraceStatus string

const (
	// TraceAccepted 表示分析成功并接受输入串。
	TraceAccepted TraceStatus = "accepted"
	// TraceRejected 表示分析正常完成，但输入串不符合文法。
	TraceRejected TraceStatus = "rejected"
	// TraceInconclusive 表示因文法冲突、非有效文法或资源超限而无法得出确定性结论。
	TraceInconclusive TraceStatus = "inconclusive"
)

// Limits 定义文法与输入的规模保护上限。
type Limits struct {
	MaxProductions  int
	MaxNonterminals int
	MaxTerminals    int
	MaxInputTokens  int
	MaxRightLength  int
	MaxTotalSymbols int
}

// DefaultLimits 返回默认规模限制。
func DefaultLimits() Limits {
	return Limits{
		MaxProductions:  200,
		MaxNonterminals: 100,
		MaxTerminals:    150,
		MaxInputTokens:  1000,
		MaxRightLength:  64,
		MaxTotalSymbols: 2000,
	}
}

// TraceLimits 定义单次语法分析过程的步数、栈深度及轨迹规模保护上限。
type TraceLimits struct {
	MaxSteps        int
	MaxStackDepth   int
	MaxTraceSymbols int
}

// DefaultTraceLimits 返回默认分析执行限制。
func DefaultTraceLimits() TraceLimits {
	return TraceLimits{
		MaxSteps:        10000,
		MaxStackDepth:   2000,
		MaxTraceSymbols: 200000,
	}
}

// Production 表示一条上下文无关文法产生式 Left -> Right。
type Production struct {
	Left  string   `json:"left"`
	Right []string `json:"right"`
}

// String 返回产生式的可读表示，空右部以 ε 展示。
func (p Production) String() string {
	rhs := strings.Join(p.Right, " ")
	if rhs == "" {
		rhs = Epsilon
	}
	return p.Left + " -> " + rhs
}

// Grammar 表示解析后的上下文无关文法。
type Grammar struct {
	Start        string       `json:"start"`
	Nonterminals []string     `json:"nonterminals"`
	Terminals    []string     `json:"terminals"`
	Productions  []Production `json:"productions"`
}

// Set 表示字符串集合，JSON 序列化为以元素为键、true 为值的对象。
type Set map[string]bool

// Add 向集合中添加元素，若为新增元素则返回 true。
func (s Set) Add(x string) bool {
	if s[x] {
		return false
	}
	s[x] = true
	return true
}

// Union 将 other 中的元素并入当前集合，若有新增元素则返回 true。
func (s Set) Union(other Set) bool {
	changed := false
	for x := range other {
		if s.Add(x) {
			changed = true
		}
	}
	return changed
}

// Sorted 返回按字典序排列的集合元素切片。
func (s Set) Sorted() []string {
	out := make([]string, 0, len(s))
	for x := range s {
		out = append(out, x)
	}
	sort.Strings(out)
	return out
}

// Contains 判断切片中是否包含指定字符串。
func Contains(xs []string, x string) bool {
	for _, y := range xs {
		if y == x {
			return true
		}
	}
	return false
}

// Clone 复制字符串切片，保留非 nil 空切片语义。
func Clone(xs []string) []string {
	if len(xs) == 0 {
		return []string{}
	}
	out := make([]string, len(xs))
	copy(out, xs)
	return out
}

// IsNT 判断符号是否为非终结符。
func (g Grammar) IsNT(x string) bool {
	return Contains(g.Nonterminals, x)
}

// TotalSymbols 返回文法所有产生式右部的符号总数。
func (g Grammar) TotalSymbols() int {
	total := 0
	for _, p := range g.Productions {
		total += len(p.Right)
	}
	return total
}

// ValidateLimits 检查文法规模是否在允许范围内。
func (g Grammar) ValidateLimits(limits Limits) error {
	if limits.MaxProductions > 0 && len(g.Productions) > limits.MaxProductions {
		return fmt.Errorf("产生式数量 %d 超过上限 %d", len(g.Productions), limits.MaxProductions)
	}
	if limits.MaxNonterminals > 0 && len(g.Nonterminals) > limits.MaxNonterminals {
		return fmt.Errorf("非终结符数量 %d 超过上限 %d", len(g.Nonterminals), limits.MaxNonterminals)
	}
	if limits.MaxTerminals > 0 && len(g.Terminals) > limits.MaxTerminals {
		return fmt.Errorf("终结符数量 %d 超过上限 %d", len(g.Terminals), limits.MaxTerminals)
	}
	totalSymbols := 0
	for _, p := range g.Productions {
		if limits.MaxRightLength > 0 && len(p.Right) > limits.MaxRightLength {
			return fmt.Errorf("产生式 %q 右部长度 %d 超过上限 %d", p.String(), len(p.Right), limits.MaxRightLength)
		}
		totalSymbols += len(p.Right)
	}
	if limits.MaxTotalSymbols > 0 && totalSymbols > limits.MaxTotalSymbols {
		return fmt.Errorf("文法总符号数 %d 超过上限 %d", totalSymbols, limits.MaxTotalSymbols)
	}
	return nil
}

// ParseError 表示文法解析错误，携带可选的 1-based 行号以便编辑器精确定位。
type ParseError struct {
	Line    int
	Message string
}

func (e *ParseError) Error() string {
	if e.Line > 0 {
		return fmt.Sprintf("第 %d 行：%s", e.Line, e.Message)
	}
	return e.Message
}

// Parse 解析文本形式的上下文无关文法。
func Parse(text string) (Grammar, error) {
	g := Grammar{
		Nonterminals: []string{},
		Terminals:    []string{},
		Productions:  []Production{},
	}
	seen := Set{}
	for i, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		line = strings.ReplaceAll(line, "→", "->")
		parts := strings.Split(line, "->")
		if len(parts) != 2 {
			return Grammar{}, &ParseError{Line: i + 1, Message: "需要一个 ->"}
		}
		lhs := strings.TrimSpace(parts[0])
		if len(strings.Fields(lhs)) != 1 || lhs == Epsilon || lhs == End || strings.Contains(lhs, "|") {
			return Grammar{}, &ParseError{Line: i + 1, Message: "非法产生式左部"}
		}
		if !Contains(g.Nonterminals, lhs) {
			g.Nonterminals = append(g.Nonterminals, lhs)
		}
		if g.Start == "" {
			g.Start = lhs
		}
		for _, alt := range strings.Split(parts[1], "|") {
			syms := strings.Fields(alt)
			if len(syms) == 0 {
				return Grammar{}, &ParseError{Line: i + 1, Message: "空产生式请写 ε"}
			}
			if len(syms) == 1 && syms[0] == Epsilon {
				syms = []string{}
			}
			if Contains(syms, Epsilon) || Contains(syms, End) {
				return Grammar{}, &ParseError{Line: i + 1, Message: "ε 必须单独出现，# 是保留符号"}
			}
			key := lhs + " -> " + strings.Join(syms, " ")
			if seen.Add(key) {
				g.Productions = append(g.Productions, Production{Left: lhs, Right: syms})
			}
		}
	}
	if g.Start == "" {
		return Grammar{}, &ParseError{Line: 1, Message: "文法不能为空"}
	}
	for _, p := range g.Productions {
		for _, s := range p.Right {
			if !g.IsNT(s) && !Contains(g.Terminals, s) {
				g.Terminals = append(g.Terminals, s)
			}
		}
	}
	return g, nil
}

// Tokens 将待分析输入串切分为终结符序列。
func (g Grammar) Tokens(input string) ([]string, error) {
	input = strings.TrimSpace(input)
	if input == "" || input == Epsilon {
		return []string{}, nil
	}
	toks := strings.Fields(input)
	// [DEF-04] B1 修复；后续在 ai-baseline 上复现实验：终结符集合为空时不拆分输入 token。
	if len(toks) == 1 && len(g.Terminals) > 0 && !Contains(g.Terminals, toks[0]) {
		single := true
		for _, t := range g.Terminals {
			if utf8.RuneCountInString(t) != 1 {
				single = false
				break
			}
		}
		if single {
			toks = []string{}
			for _, c := range input {
				toks = append(toks, string(c))
			}
		}
	}
	for _, t := range toks {
		if !Contains(g.Terminals, t) {
			return nil, fmt.Errorf("未知终结符 %q（多字符 token 请用空格分隔）", t)
		}
	}
	return toks, nil
}

// StepMeta 描述分析步骤的结构化语义，供前端可靠联动表格、项目集与自动机，避免解析自然语言动作文本。
// 时间语义约定：每一步的 Stack 与 Input 均为执行该步骤 Action 之前的状态快照。
type StepMeta struct {
	Kind             string   `json:"kind"`
	Nonterminal      string   `json:"nonterminal,omitempty"`
	Terminal         string   `json:"terminal,omitempty"`
	Production       *int     `json:"production,omitempty"`
	LeftTerminal     string   `json:"leftTerminal,omitempty"`
	RightTerminal    string   `json:"rightTerminal,omitempty"`
	Relation         string   `json:"relation,omitempty"`
	HandleStart      *int     `json:"handleStart,omitempty"`
	Handle           []string `json:"handle,omitempty"`
	ReducedTo        []string `json:"reducedTo,omitempty"`
	State            *int     `json:"state,omitempty"`
	NextState        *int     `json:"nextState,omitempty"`
	GotoFromState    *int     `json:"gotoFromState,omitempty"`
	TransitionSymbol string   `json:"transitionSymbol,omitempty"`
	ActionCode       string   `json:"actionCode,omitempty"`
}

// IntPtr 返回整数指针的便捷辅助函数。
func IntPtr(v int) *int {
	return &v
}

// Step 表示语法分析过程中的单步快照（Stack 与 Input 为执行 Action 前的状态）。
type Step struct {
	Number int       `json:"number"`
	Stack  []string  `json:"stack"`
	Input  []string  `json:"input"`
	Action string    `json:"action"`
	Meta   *StepMeta `json:"meta,omitempty"`
}

// Trace 表示完整的语法分析执行轨迹。
type Trace struct {
	Status       TraceStatus `json:"status"`
	Accepted     bool        `json:"accepted"`
	Steps        []Step      `json:"steps"`
	Error        string      `json:"error,omitempty"`
	totalSymbols int
}

// Add 记录一步分析快照。
func (t *Trace) Add(stack, input []string, action string) {
	t.AddWithMeta(stack, input, action, nil)
}

// AddWithMeta 记录一步带结构化元数据的分析快照。
func (t *Trace) AddWithMeta(stack, input []string, action string, meta *StepMeta) {
	t.totalSymbols += len(stack) + len(input)
	t.Steps = append(t.Steps, Step{
		Number: len(t.Steps) + 1,
		Stack:  Clone(stack),
		Input:  Clone(input),
		Action: action,
		Meta:   meta,
	})
}

// Accept 标记输入串被文法接受并追加最终步骤。
func (t *Trace) Accept(stack, input []string, action string) {
	t.AcceptWithMeta(stack, input, action, &StepMeta{Kind: "accept"})
}

// AcceptWithMeta 标记接受并记录结构化元数据。
func (t *Trace) AcceptWithMeta(stack, input []string, action string, meta *StepMeta) {
	t.Status = TraceAccepted
	t.Accepted = true
	t.Error = ""
	t.AddWithMeta(stack, input, action, meta)
}

// Reject 标记输入串因语法错误被拒绝并追加最终步骤。
func (t *Trace) Reject(stack, input []string, reason string) {
	t.RejectWithMeta(stack, input, reason, &StepMeta{Kind: "reject"})
}

// RejectWithMeta 标记拒绝并记录结构化元数据。
func (t *Trace) RejectWithMeta(stack, input []string, reason string, meta *StepMeta) {
	t.Status = TraceRejected
	t.Accepted = false
	t.Error = reason
	t.AddWithMeta(stack, input, "拒绝: "+reason, meta)
}

// Inconclusive 标记因文法冲突或资源超限而无法完成确定性分析。
func (t *Trace) Inconclusive(stack, input []string, reason string) {
	t.InconclusiveWithMeta(stack, input, reason, &StepMeta{Kind: "inconclusive"})
}

// InconclusiveWithMeta 标记无法判定并记录结构化元数据。
func (t *Trace) InconclusiveWithMeta(stack, input []string, reason string, meta *StepMeta) {
	t.Status = TraceInconclusive
	t.Accepted = false
	t.Error = reason
	t.AddWithMeta(stack, input, "中止: "+reason, meta)
}

// Fail 为兼容旧调用保留，语义等价于 Reject。
func (t *Trace) Fail(stack, input []string, reason string) {
	t.Reject(stack, input, reason)
}

// TotalRecordedSymbols 返回轨迹中已记录的累计符号数量（所有步骤 stack 与 input 长度之和）。
func (t Trace) TotalRecordedSymbols() int {
	return t.totalSymbols
}

func truncateSlice(xs []string, limit int) []string {
	if limit <= 0 {
		return []string{}
	}
	if len(xs) <= limit {
		return Clone(xs)
	}
	if limit == 1 {
		return []string{"..."}
	}
	out := make([]string, limit)
	copy(out, xs[:limit-1])
	out[limit-1] = "..."
	return out
}

// CheckLimits 检查当前分析栈深度与累计轨迹规模是否超限。
// 若超限，按剩余预算截断终止快照，将轨迹置为 inconclusive 并返回 false，
// 从而严格保证终止快照不会导致累计轨迹规模或栈深度越界。
func (t *Trace) CheckLimits(stack, input []string, limits TraceLimits) bool {
	var reason string
	if limits.MaxStackDepth > 0 && len(stack) > limits.MaxStackDepth {
		reason = fmt.Sprintf("分析栈深度 %d 超过上限 %d", len(stack), limits.MaxStackDepth)
	} else if limits.MaxTraceSymbols > 0 && t.totalSymbols+len(stack)+len(input) > limits.MaxTraceSymbols {
		reason = fmt.Sprintf("累计分析轨迹规模 %d 超过上限 %d", t.totalSymbols+len(stack)+len(input), limits.MaxTraceSymbols)
	}
	if reason == "" {
		return true
	}

	snapStack := Clone(stack)
	snapInput := Clone(input)
	if limits.MaxStackDepth > 0 && len(snapStack) > limits.MaxStackDepth {
		snapStack = truncateSlice(snapStack, limits.MaxStackDepth)
	}
	if limits.MaxTraceSymbols > 0 {
		remaining := limits.MaxTraceSymbols - t.totalSymbols
		if remaining <= 0 {
			snapStack = []string{}
			snapInput = []string{}
		} else if len(snapStack)+len(snapInput) > remaining {
			stackBudget := remaining / 2
			if stackBudget > len(snapStack) {
				stackBudget = len(snapStack)
			}
			inputBudget := remaining - stackBudget
			if inputBudget > len(snapInput) {
				inputBudget = len(snapInput)
				stackBudget = remaining - inputBudget
			}
			snapStack = truncateSlice(snapStack, stackBudget)
			snapInput = truncateSlice(snapInput, inputBudget)
		}
	}
	t.Inconclusive(snapStack, snapInput, reason)
	return false
}
