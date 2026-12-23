import { formatGrammarText, formatProduction, sortedSetKeys, type AnalysisSnapshot, type LL1Result, type LR0Result, type OperatorResult, type TransformResult } from '../types/api'

/**
 * 将当前已验证一致的分析快照导出为结构化 Markdown 报告，便于教学复制或课设记录。
 */
export function buildMarkdownReport(snap: AnalysisSnapshot): string {
  const lines: string[] = []
  const resp = snap.response
  lines.push(`# Compiler Analysis Report (${snap.method})`)
  lines.push('')
  lines.push('## 输入文法')
  lines.push('```text')
  lines.push(snap.grammarText.trim())
  lines.push('```')
  if (snap.inputText) {
    lines.push('')
    lines.push(`- **待分析符号串**：\`${snap.inputText}\``)
  }
  lines.push(`- **后端耗时**：${snap.durationMs} ms`)
  lines.push('')

  if (resp.grammar && resp.result) {
    if (snap.method === 'll1') {
      const r = resp.result as LL1Result
      lines.push(`## LL(1) 分析结论：${r.isLL1 ? '满足 LL(1)' : '存在冲突 / 非 LL(1)'}`)
      lines.push('')
      lines.push('| 非终结符 | FIRST | FOLLOW |')
      lines.push('| --- | --- | --- |')
      for (const nt of resp.grammar.nonterminals) {
        lines.push(`| \`${nt}\` | ${sortedSetKeys(r.first[nt]).join(', ') || '∅'} | ${sortedSetKeys(r.follow[nt]).join(', ') || '∅'} |`)
      }
      if (r.conflicts.length > 0) {
        lines.push('')
        lines.push('### 冲突诊断')
        r.conflicts.forEach((c) => lines.push(`- ${c}`))
      }
    } else if (snap.method === 'operator') {
      const r = resp.result as OperatorResult
      lines.push(`## 算符优先分析结论：${r.valid ? '有效算符优先文法' : '存在错误或冲突'}`)
      lines.push('')
      lines.push('| 非终结符 | FIRSTVT | LASTVT |')
      lines.push('| --- | --- | --- |')
      for (const nt of resp.grammar.nonterminals) {
        lines.push(`| \`${nt}\` | ${sortedSetKeys(r.firstVT[nt]).join(', ') || '∅'} | ${sortedSetKeys(r.lastVT[nt]).join(', ') || '∅'} |`)
      }
    } else if (snap.method === 'lr0') {
      const r = resp.result as LR0Result
      lines.push(`## LR(0) 分析结论：${r.valid ? '无冲突 LR(0)' : '存在冲突'}（${r.states.length} 状态 / ${r.transitions.length} 转移边）`)
      lines.push('')
      lines.push('### 增广产生式')
      r.productions.forEach((p, idx) => lines.push(`- [${idx}] \`${formatProduction(p)}\``))
    } else {
      const r = resp.result as TransformResult
      lines.push(`## 文法变换结果（${snap.method}）`)
      lines.push('```text')
      lines.push(formatGrammarText(r.grammar))
      lines.push('```')
      if (r.steps.length > 0) {
        lines.push('')
        lines.push('### 变换步骤')
        r.steps.forEach((s, i) => lines.push(`${i + 1}. ${s}`))
      }
    }
  }

  if (resp.trace) {
    lines.push('')
    lines.push(`## 分析轨迹（状态：${resp.trace.status}，共 ${resp.trace.steps.length} 步）`)
    if (resp.trace.error) {
      lines.push(`> 诊断：${resp.trace.error}`)
    }
    lines.push('')
    lines.push('| 步数 | 分析栈 | 剩余输入 | 动作 |')
    lines.push('| ---: | --- | --- | --- |')
    for (const s of resp.trace.steps) {
      lines.push(`| ${s.number} | \`${s.stack.join(' ')}\` | \`${s.input.join(' ')}\` | ${s.action} |`)
    }
  }

  return lines.join('\n')
}

export function buildJsonExport(snap: AnalysisSnapshot): string {
  return JSON.stringify(
    {
      method: snap.method,
      grammarText: snap.grammarText,
      inputText: snap.inputText,
      durationMs: snap.durationMs,
      response: snap.response,
    },
    null,
    2,
  )
}
