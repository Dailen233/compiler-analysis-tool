import { describe, expect, it, vi, afterEach } from 'vitest'
import { mount } from '@vue/test-utils'
import { useAnalyzer } from '../composables/useAnalyzer'
import { buildJsonExport, buildMarkdownReport } from '../utils/exportResult'
import WorkbenchView from '../views/WorkbenchView.vue'
import type { AnalysisSnapshot } from '../types/api'

describe('B6 P0 Edge Audits (reproducing real B5 boundary defects)', () => {
  afterEach(() => {
    vi.unstubAllGlobals()
  })

  it('B6-DEF-01a: ignores error response from stale grammar when user edited grammar in-flight', async () => {
    let resolveErr!: (res: Response) => void
    vi.stubGlobal(
      'fetch',
      vi.fn().mockImplementationOnce(
        () =>
          new Promise<Response>((resolve) => {
            resolveErr = resolve
          }),
      ),
    )

    const analyzer = useAnalyzer()
    analyzer.grammarText.value = 'S -> a |'
    const pending = analyzer.runAnalysis()

    // 请求在途时，用户将文法修改为合法的新文法
    analyzer.grammarText.value = 'S -> a'

    // 旧请求返回 400 非法文法错误
    resolveErr(
      new Response(
        JSON.stringify({ error: '第 1 行：空产生式请写 ε', errorCode: 'invalid_grammar', errorLine: 1 }),
        { status: 400, headers: { 'Content-Type': 'application/json' } },
      ),
    )
    await pending

    // 旧请求的错误不得污染当前已编辑的文法 B
    expect(analyzer.errorState.value).toBeNull()
    expect(analyzer.activeErrorLine.value).toBeUndefined()
  })

  it('B6-DEF-01b: ignores stale error response when user switched method or cleared workspace in-flight', async () => {
    let resolveErr!: (res: Response) => void
    vi.stubGlobal(
      'fetch',
      vi.fn().mockImplementationOnce(
        () =>
          new Promise<Response>((resolve) => {
            resolveErr = resolve
          }),
      ),
    )

    const analyzer = useAnalyzer()
    analyzer.method.value = 'll1'
    analyzer.grammarText.value = 'S -> #'
    const pending = analyzer.runAnalysis()

    // 切换算法（不自动运行），旧请求随后报错
    analyzer.selectMethod('lr0', false)
    resolveErr(
      new Response(JSON.stringify({ error: '第 1 行：# 是保留符号', errorCode: 'invalid_grammar', errorLine: 1 }), {
        status: 400,
        headers: { 'Content-Type': 'application/json' },
      }),
    )
    await pending

    expect(analyzer.errorState.value).toBeNull()
  })

  it('B6-DEF-01c: slow stale refreshHealth failure does not overwrite online status established by newer analyze success', async () => {
    let rejectHealth!: (err: unknown) => void
    const fetchMock = vi.fn().mockImplementation((url: string) => {
      if (url === '/api/health') {
        return new Promise<Response>((_res, rej) => {
          rejectHealth = rej
        })
      }
      return Promise.resolve(
        new Response(
          JSON.stringify({
            grammar: { start: 'S', nonterminals: ['S'], terminals: ['a'], productions: [{ left: 'S', right: ['a'] }] },
            result: { first: {}, follow: {}, select: [], table: {}, conflicts: [], isLL1: true },
            trace: { status: 'accepted', accepted: true, steps: [] },
          }),
          { status: 200, headers: { 'Content-Type': 'application/json' } },
        ),
      )
    })
    vi.stubGlobal('fetch', fetchMock)

    const analyzer = useAnalyzer()
    const healthPromise = analyzer.refreshHealth()

    // 健康检查还在路上时，分析请求已成功确认后端在线
    await analyzer.runAnalysis()
    expect(analyzer.backendStatus.value).toBe('online')

    // 旧健康检查随后失败，不应把在线状态倒退为 offline
    rejectHealth(new TypeError('Failed to fetch'))
    await healthPromise
    expect(analyzer.backendStatus.value).toBe('online')
  })

  it('B6-DEF-01d: editing grammar after invalid_grammar error clears stale visible error card', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue(
        new Response(
          JSON.stringify({ error: '第 1 行：非法产生式左部', errorCode: 'invalid_grammar', errorLine: 1 }),
          { status: 400, headers: { 'Content-Type': 'application/json' } },
        ),
      ),
    )

    const analyzer = useAnalyzer()
    analyzer.grammarText.value = 'A B -> a'
    await analyzer.runAnalysis()
    expect(analyzer.errorState.value?.category).toBe('invalid_grammar')

    // 用户修正文法后，针对旧文法的错误状态不再作为当前错误展示
    analyzer.grammarText.value = 'A -> a'
    expect(analyzer.visibleErrorState.value).toBeNull()
  })

  it('B6-DEF-02: global Space / Arrow shortcuts do not hijack focused buttons or open HelpModal', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockImplementation((url: string) => {
        if (url === '/api/health') {
          return Promise.resolve(new Response(JSON.stringify({ status: 'ok' }), { status: 200, headers: { 'Content-Type': 'application/json' } }))
        }
        return Promise.resolve(
          new Response(
            JSON.stringify({
              grammar: { start: 'S', nonterminals: ['S'], terminals: ['a'], productions: [{ left: 'S', right: ['a'] }] },
              result: { first: { S: { a: true } }, follow: { S: { '#': true } }, select: [{ a: true }], table: { S: { a: [0] } }, conflicts: [], isLL1: true },
              trace: {
                status: 'accepted',
                accepted: true,
                steps: [
                  { number: 1, stack: ['#', 'S'], input: ['a', '#'], action: 'S -> a', meta: { kind: 'expand', nonterminal: 'S', terminal: 'a', production: 0 } },
                  { number: 2, stack: ['#', 'a'], input: ['a', '#'], action: '匹配 a', meta: { kind: 'match', terminal: 'a' } },
                ],
              },
            }),
            { status: 200, headers: { 'Content-Type': 'application/json' } },
          ),
        )
      }),
    )

    const wrapper = mount(WorkbenchView, { attachTo: document.body })
    await new Promise((r) => setTimeout(r, 30))

    // 1. 当焦点在 button 上按 Space，全局键盘监听不应 preventDefault 劫持按钮
    const helpBtn = wrapper.get('[data-testid="help-button"]').element as HTMLButtonElement
    helpBtn.focus()
    const spaceEvent = new KeyboardEvent('keydown', { key: ' ', bubbles: true, cancelable: true })
    helpBtn.dispatchEvent(spaceEvent)
    expect(spaceEvent.defaultPrevented).toBe(false)

    // 2. 打开帮助弹窗后，按 ArrowRight 不应驱动后台轨迹步进
    await wrapper.get('[data-testid="help-button"]').trigger('click')
    const arrowEvent = new KeyboardEvent('keydown', { key: 'ArrowRight', bubbles: true, cancelable: true })
    window.dispatchEvent(arrowEvent)
    expect(wrapper.get('[data-testid="playback-counter"]').text()).toContain('第 1 / 2 步')

    wrapper.unmount()
  })

  it('B6-DEF-03: buildMarkdownReport escapes pipe characters in table cells safely', () => {
    const snap: AnalysisSnapshot = {
      id: 1,
      method: 'll1',
      grammarText: 'S -> a | b',
      inputText: 'a',
      durationMs: 2,
      timestamp: 0,
      response: {
        grammar: {
          start: 'S',
          nonterminals: ['S'],
          terminals: ['a|b'],
          productions: [{ left: 'S', right: ['a|b'] }],
        },
        result: {
          first: { S: { 'a|b': true } },
          follow: { S: { '#': true } },
          select: [{ 'a|b': true }],
          table: { S: { 'a|b': [0] } },
          conflicts: [],
          isLL1: true,
        },
        trace: {
          status: 'accepted',
          accepted: true,
          steps: [{ number: 1, stack: ['#', 'S'], input: ['a|b', '#'], action: 'S -> a|b' }],
        },
      },
    }
    const md = buildMarkdownReport(snap)
    expect(md).toContain('a\\|b')

    const parsed = JSON.parse(buildJsonExport(snap))
    expect(parsed.id).toBe(snap.id)
    expect(parsed.method).toBe('ll1')
    expect(parsed.response.trace.status).toBe('accepted')
  })

  it('B6-DEF-03b & P1: shows real error feedback when clipboard copy fails and toggles presentation mode', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockImplementation((url: string) => {
        if (url === '/api/health') {
          return Promise.resolve(new Response(JSON.stringify({ status: 'ok' }), { status: 200, headers: { 'Content-Type': 'application/json' } }))
        }
        return Promise.resolve(
          new Response(
            JSON.stringify({
              grammar: { start: 'S', nonterminals: ['S'], terminals: ['a'], productions: [{ left: 'S', right: ['a'] }] },
              result: { first: { S: { a: true } }, follow: { S: { '#': true } }, select: [{ a: true }], table: { S: { a: [0] } }, conflicts: [], isLL1: true },
              trace: { status: 'accepted', accepted: true, steps: [{ number: 1, stack: ['#'], input: ['#'], action: '接受' }] },
            }),
            { status: 200, headers: { 'Content-Type': 'application/json' } },
          ),
        )
      }),
    )
    Object.defineProperty(navigator, 'clipboard', {
      configurable: true,
      value: { writeText: vi.fn().mockRejectedValue(new Error('Permission denied')) },
    })

    const wrapper = mount(WorkbenchView)
    await new Promise((r) => setTimeout(r, 30))

    await wrapper.get('[data-testid="export-copy-btn"]').trigger('click')
    await new Promise((r) => setTimeout(r, 10))
    expect(wrapper.get('[data-testid="copy-feedback"]').text()).toContain('复制失败')

    // 课堂演示模式开关
    await wrapper.get('[data-testid="presentation-toggle"]').trigger('click')
    expect(document.documentElement.getAttribute('data-presentation')).toBe('true')
    await wrapper.get('[data-testid="presentation-toggle"]').trigger('click')
    expect(document.documentElement.getAttribute('data-presentation')).toBe('false')
    wrapper.unmount()
  })
})
