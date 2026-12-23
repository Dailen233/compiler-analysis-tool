export type AnalysisMethod = 'll1' | 'operator' | 'lr0' | 'left-recursion' | 'factor'

export type TraceStatus = 'accepted' | 'rejected' | 'inconclusive'

export type ApiErrorCode =
  | 'method_not_allowed'
  | 'invalid_json'
  | 'invalid_method'
  | 'invalid_grammar'
  | 'grammar_limit_exceeded'

export type ErrorCategory =
  | 'backend_offline'
  | 'network_error'
  | 'server_error'
  | 'invalid_grammar'
  | 'request_error'

export type StepKind =
  | 'expand'
  | 'match'
  | 'shift'
  | 'reduce'
  | 'accept'
  | 'reject'
  | 'inconclusive'

export interface Production {
  left: string
  right: string[]
}

export interface Grammar {
  start: string
  nonterminals: string[]
  terminals: string[]
  productions: Production[]
}

export type SymbolSet = Record<string, boolean>

export interface LL1Result {
  first: Record<string, SymbolSet>
  follow: Record<string, SymbolSet>
  select: SymbolSet[]
  table: Record<string, Record<string, number[]>>
  conflicts: string[]
  isLL1: boolean
}

export interface OperatorResult {
  firstVT: Record<string, SymbolSet>
  lastVT: Record<string, SymbolSet>
  table: Record<string, Record<string, string[]>>
  conflicts: string[]
  errors: string[]
  valid: boolean
}

export interface LR0Item {
  production: number
  dot: number
}

export interface LR0Transition {
  from: number
  symbol: string
  to: number
}

export interface LR0Result {
  productions: Production[]
  states: LR0Item[][]
  transitions: LR0Transition[]
  action: Record<string, Record<string, string[]>>
  goto: Record<string, Record<string, number>>
  conflicts: string[]
  valid: boolean
  error?: string
}

export interface TransformResult {
  grammar: Grammar
  steps: string[]
  error?: string
  leftRecursive: string[]
  leftFactored: boolean
}

/**
 * 后端分析步骤的结构化语义元数据。
 * 时间语义：每一步的 stack 与 input 均为执行该步骤 action 之前的状态快照。
 */
export interface StepMeta {
  kind: StepKind
  nonterminal?: string
  terminal?: string
  production?: number
  leftTerminal?: string
  rightTerminal?: string
  relation?: '<' | '=' | '>'
  handleStart?: number
  handle?: string[]
  reducedTo?: string[]
  state?: number
  nextState?: number
  gotoFromState?: number
  transitionSymbol?: string
  actionCode?: string
}

export interface TraceStep {
  number: number
  stack: string[]
  input: string[]
  action: string
  meta?: StepMeta
}

export interface Trace {
  status: TraceStatus
  accepted: boolean
  steps: TraceStep[]
  error?: string
}

export interface AnalyzeRequest {
  grammar: string
  input: string
  method: AnalysisMethod
}

export type AnalysisResultPayload = LL1Result | OperatorResult | LR0Result | TransformResult

export interface AnalyzeResponse<T = AnalysisResultPayload> {
  grammar?: Grammar
  result?: T
  trace?: Trace
  inputError?: string
  error?: string
  errorCode?: ApiErrorCode
  errorLine?: number
}

export interface HealthResponse {
  status: string
}

/**
 * 不可变分析结果快照：将响应严格绑定到发起该请求时的算法、文法与输入串。
 */
export interface AnalysisSnapshot {
  readonly id: number
  readonly method: AnalysisMethod
  readonly grammarText: string
  readonly inputText: string
  readonly response: AnalyzeResponse
  readonly durationMs: number
  readonly timestamp: number
}

export interface RequestErrorState {
  readonly requestId: number
  readonly category: ErrorCategory
  readonly title: string
  readonly message: string
  readonly recoveryHint: string
  readonly status: number
  readonly errorCode?: ApiErrorCode
  readonly errorLine?: number
  readonly methodAtError: AnalysisMethod
  readonly grammarAtError: string
  readonly inputAtError: string
}

export function formatProduction(p: Production): string {
  const rhs = p.right.length === 0 ? 'ε' : p.right.join(' ')
  return `${p.left} -> ${rhs}`
}

export function formatGrammarText(g: Grammar): string {
  const grouped = new Map<string, string[]>()
  for (const nt of g.nonterminals) {
    grouped.set(nt, [])
  }
  for (const p of g.productions) {
    const list = grouped.get(p.left) ?? []
    list.push(p.right.length === 0 ? 'ε' : p.right.join(' '))
    grouped.set(p.left, list)
  }
  const lines: string[] = []
  for (const [lhs, rhss] of grouped.entries()) {
    if (rhss.length > 0) {
      lines.push(`${lhs} -> ${rhss.join(' | ')}`)
    }
  }
  return lines.join('\n')
}

export function sortedSetKeys(set: SymbolSet | undefined): string[] {
  if (!set) return []
  return Object.keys(set).sort()
}
