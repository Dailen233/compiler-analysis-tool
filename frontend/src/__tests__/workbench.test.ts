import { describe, expect, it, vi, beforeEach, afterEach } from 'vitest'
import { mount } from '@vue/test-utils'
import { useAnalyzer } from '../composables/useAnalyzer'
import TracePanel from '../components/TracePanel.vue'
import LL1ResultView from '../components/LL1ResultView.vue'
import { formatGrammarText, type Grammar, type LL1Result, type TraceStep } from '../types/api'

const defaultTraceProps = {
  currentIndex: 0,
  currentStep: null as TraceStep | null,
  isPlaying: false,
  speedMs: 700 as const,
  canStepPrev: false,
  canStepNext: false,
}

describe('useAnalyzer race condition & file import', () => {
  beforeEach(() => {
    vi.restoreAllMocks()
  })

  afterEach(() => {
    vi.unstubAllGlobals()
  })

  it('ignores stale out-of-order responses when a newer request finishes first', async () => {
    let resolveFirst!: (value: Response) => void
    let resolveSecond!: (value: Response) => void

    const fetchMock = vi
      .fn()
      .mockImplementationOnce(
        () =>
          new Promise<Response>((resolve) => {
            resolveFirst = resolve
          }),
      )
      .mockImplementationOnce(
        () =>
          new Promise<Response>((resolve) => {
            resolveSecond = resolve
          }),
      )
    vi.stubGlobal('fetch', fetchMock)

    const analyzer = useAnalyzer()
    analyzer.grammarText.value = 'S -> a'
    analyzer.inputText.value = 'a'

    const p1 = analyzer.runAnalysis()
    analyzer.grammarText.value = 'S -> b'
    analyzer.inputText.value = 'b'
    const p2 = analyzer.runAnalysis()

    resolveSecond(
      new Response(
        JSON.stringify({
          grammar: { start: 'S', nonterminals: ['S'], terminals: ['b'], productions: [{ left: 'S', right: ['b'] }] },
          result: { first: {}, follow: {}, select: [], table: {}, conflicts: [], isLL1: true },
          trace: { status: 'accepted', accepted: true, steps: [] },
        }),
        { status: 200, headers: { 'Content-Type': 'application/json' } },
      ),
    )
    await p2

    resolveFirst(
      new Response(
        JSON.stringify({
          grammar: { start: 'S', nonterminals: ['S'], terminals: ['a'], productions: [{ left: 'S', right: ['a'] }] },
          result: { first: {}, follow: {}, select: [], table: {}, conflicts: [], isLL1: true },
          trace: { status: 'rejected', accepted: false, steps: [] },
        }),
        { status: 200, headers: { 'Content-Type': 'application/json' } },
      ),
    )
    await p1

    expect(analyzer.response.value?.grammar?.terminals).toEqual(['b'])
    expect(analyzer.response.value?.trace?.status).toBe('accepted')
  })

  it('validates imported grammar files properly', async () => {
    const analyzer = useAnalyzer()

    const badFile = new File(['abc'], 'demo.png', { type: 'image/png' })
    expect(await analyzer.importGrammarFile(badFile)).toBe(false)
    expect(analyzer.fileError.value).toContain('不支持的文件格式')

    const emptyFile = new File([''], 'empty.txt', { type: 'text/plain' })
    expect(await analyzer.importGrammarFile(emptyFile)).toBe(false)
    expect(analyzer.fileError.value).toContain('内容为空')

    const okFile = new File(['S -> a b\r\n'], 'sample.cfg', { type: 'text/plain' })
    expect(await analyzer.importGrammarFile(okFile)).toBe(true)
    expect(analyzer.grammarText.value).toBe('S -> a b')
    expect(analyzer.importedFileName.value).toBe('sample.cfg')
    expect(analyzer.fileError.value).toBe('')
  })

  it('handles offline backend gracefully', async () => {
    vi.stubGlobal('fetch', vi.fn().mockRejectedValue(new TypeError('Failed to fetch')))
    const analyzer = useAnalyzer()
    await analyzer.refreshHealth()
    expect(analyzer.backendStatus.value).toBe('offline')

    await analyzer.runAnalysis()
    expect(analyzer.errorState.value?.category).toBe('backend_offline')
    expect(analyzer.errorState.value?.title).toBe('后端服务不可用')
  })
})

describe('UI components', () => {
  it('renders accepted, rejected, and inconclusive badges distinctly in TracePanel', () => {
    const step1: TraceStep = { number: 1, stack: ['#'], input: ['#'], action: '接受', meta: { kind: 'accept' } }
    const wAcc = mount(TracePanel, {
      props: {
        ...defaultTraceProps,
        currentStep: step1,
        trace: { status: 'accepted', accepted: true, steps: [step1] },
      },
    })
    expect(wAcc.get('[data-testid="trace-status-badge"]').text()).toContain('accepted')

    const wRej = mount(TracePanel, {
      props: {
        ...defaultTraceProps,
        trace: { status: 'rejected', accepted: false, error: '期望 id，实际 +', steps: [] },
      },
    })
    expect(wRej.get('[data-testid="trace-status-badge"]').text()).toContain('rejected')
    expect(wRej.get('[data-testid="trace-error-message"]').text()).toContain('期望 id，实际 +')

    const wInc = mount(TracePanel, {
      props: {
        ...defaultTraceProps,
        trace: { status: 'inconclusive', accepted: false, error: '文法存在左递归', steps: [] },
      },
    })
    expect(wInc.get('[data-testid="trace-status-badge"]').text()).toContain('inconclusive')
  })

  it('highlights conflicting cells in LL1ResultView and formats grammar text', () => {
    const g: Grammar = {
      start: 'S',
      nonterminals: ['S'],
      terminals: ['a', 'b', 'c'],
      productions: [
        { left: 'S', right: ['a', 'b'] },
        { left: 'S', right: ['a', 'c'] },
      ],
    }
    const r: LL1Result = {
      first: { S: { a: true } },
      follow: { S: { '#': true } },
      select: [{ a: true }, { a: true }],
      table: { S: { a: [0, 1] } },
      conflicts: ['M[S,a]: [0 1]'],
      isLL1: false,
    }
    const wrapper = mount(LL1ResultView, { props: { grammar: g, result: r } })
    expect(wrapper.findAll('.cell-conflict').length).toBe(1)
    expect(wrapper.text()).toContain('M[S,a]: [0 1]')
    expect(formatGrammarText(g)).toBe('S -> a b | a c')
  })
})
