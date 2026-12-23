import { describe, expect, it, vi, afterEach } from 'vitest'
import { useAnalyzer } from '../composables/useAnalyzer'

describe('B5-1 Result consistency regression reproduction (against B4 baseline)', () => {
  afterEach(() => {
    vi.unstubAllGlobals()
  })

  it('reproduces B4 stale result bug: editing grammar/input or switching method must mark snapshot stale and prevent mismatched trace/actions', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue(
        new Response(
          JSON.stringify({
            grammar: {
              start: 'S',
              nonterminals: ['S'],
              terminals: ['a'],
              productions: [{ left: 'S', right: ['a'] }],
            },
            result: { first: {}, follow: {}, select: [], table: {}, conflicts: [], isLL1: true },
            trace: { status: 'accepted', accepted: true, steps: [{ number: 1, stack: ['#'], input: ['#'], action: '接受' }] },
          }),
          { status: 200, headers: { 'Content-Type': 'application/json' } },
        ),
      ),
    )

    const analyzer = useAnalyzer() as Record<string, unknown> & ReturnType<typeof useAnalyzer>
    analyzer.grammarText.value = 'S -> a'
    analyzer.inputText.value = 'a'
    analyzer.method.value = 'll1'
    await analyzer.runAnalysis()

    // B5 契约要求：存在不可变 snapshot 与 isResultStale 一致性检测
    expect('snapshot' in analyzer).toBe(true)
    expect('isResultStale' in analyzer).toBe(true)

    // 修改文法后，旧结果必须被标记为过期（stale），且不允许对不匹配结果继续操作
    analyzer.grammarText.value = 'S -> b'
    expect((analyzer.isResultStale as { value: boolean } | undefined)?.value).toBe(true)

    // 切换算法但不自动运行时，必须检测到算法不匹配（methodMismatch / stale），避免轨迹与当前算法错位
    analyzer.selectMethod('lr0', false)
    expect((analyzer.isMethodMismatch as { value: boolean } | undefined)?.value).toBe(true)
  })
})
