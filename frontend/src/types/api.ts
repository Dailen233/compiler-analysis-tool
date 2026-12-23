export type AnalysisMethod = 'll1' | 'operator' | 'lr0' | 'left-recursion' | 'factor'

export type TraceStatus = 'accepted' | 'rejected' | 'inconclusive'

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

export interface TraceStep {
  number: number
  stack: string[]
  input: string[]
  action: string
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
}

export interface HealthResponse {
  status: string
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
