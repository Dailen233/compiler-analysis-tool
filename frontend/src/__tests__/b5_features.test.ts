import { describe, expect, it, vi, afterEach } from 'vitest'
import { effectScope, shallowRef } from 'vue'
import { mount } from '@vue/test-utils'
import { useAnalyzer } from '../composables/useAnalyzer'
import { usePlayback } from '../composables/usePlayback'
import {
  AUTOMATON_HARD_LIMIT,
  AUTOMATON_LARGE_THRESHOLD,
  buildAutomatonGraph,
} from '../utils/automatonLayout'
import LL1ResultView from '../components/LL1ResultView.vue'
import OperatorResultView from '../components/OperatorResultView.vue'
import LR0ResultView from '../components/LR0ResultView.vue'
import WorkbenchView from '../views/WorkbenchView.vue'
import type { Grammar, LL1Result, LR0Result, OperatorResult, Trace } from '../types/api'

describe('B5-1 Error taxonomy & snapshot consistency', () => {
  afterEach(() => {
    vi.unstubAllGlobals()
  })

  it('classifies Vite proxy HTTP 500 non-JSON response as backend_offline instead of grammar/request error', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue(new Response('', { status: 500, headers: { 'Content-Type': 'text/plain' } })),
    )

    const analyzer = useAnalyzer()
    await analyzer.runAnalysis()

    expect(analyzer.errorState.value?.category).toBe('backend_offline')
    expect(analyzer.errorState.value?.title).toBe('后端服务不可用')
    expect(analyzer.backendStatus.value).toBe('offline')
  })

  it('extracts 1-based errorLine for invalid_grammar and clears highlight once user edits grammar', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue(
        new Response(
          JSON.stringify({
            error: '第 2 行：ε 必须单独出现，# 是保留符号',
            errorCode: 'invalid_grammar',
            errorLine: 2,
          }),
          { status: 400, headers: { 'Content-Type': 'application/json' } },
        ),
      ),
    )

    const analyzer = useAnalyzer()
    analyzer.grammarText.value = 'S -> a\nA -> #'
    await analyzer.runAnalysis()

    expect(analyzer.errorState.value?.category).toBe('invalid_grammar')
    expect(analyzer.activeErrorLine.value).toBe(2)

    // 修改文法后，旧错误行号应立即失效不再误高亮
    analyzer.grammarText.value = 'S -> a\nA -> b'
    expect(analyzer.activeErrorLine.value).toBeUndefined()
  })

  it('blocks applying transformed grammar when snapshot is stale', async () => {
    const fetchMock = vi.fn().mockResolvedValue(
      new Response(
        JSON.stringify({
          grammar: {
            start: 'E',
            nonterminals: ['E'],
            terminals: ['+'],
            productions: [{ left: 'E', right: ['E', '+'] }],
          },
          result: {
            grammar: {
              start: 'E',
              nonterminals: ['E'],
              terminals: ['a'],
              productions: [{ left: 'E', right: ['a'] }],
            },
            steps: ['done'],
            leftRecursive: ['E'],
            leftFactored: false,
          },
        }),
        { status: 200, headers: { 'Content-Type': 'application/json' } },
      ),
    )
    vi.stubGlobal('fetch', fetchMock)

    const analyzer = useAnalyzer()
    analyzer.method.value = 'left-recursion'
    analyzer.grammarText.value = 'E -> E + | a'
    await analyzer.runAnalysis()
    expect(analyzer.canInteractWithSnapshot.value).toBe(true)

    // 编辑文法使快照过期，此时 applyTransformedGrammar 必须被拦截
    analyzer.grammarText.value = 'E -> E * | b'
    expect(analyzer.isResultStale.value).toBe(true)
    expect(analyzer.canInteractWithSnapshot.value).toBe(false)

    analyzer.applyTransformedGrammar('E -> a', 'll1')
    expect(analyzer.grammarText.value).toBe('E -> E * | b')
    expect(analyzer.method.value).toBe('left-recursion')
  })
})

describe('B5-4 Playback state machine & timer cleanup', () => {
  afterEach(() => {
    vi.useRealTimers()
  })

  it('steps through trace boundaries, auto-plays, stops on disabled, and cleans up timer on dispose', () => {
    vi.useFakeTimers()

    const trace = shallowRef<Trace | undefined>({
      status: 'accepted',
      accepted: true,
      steps: [
        { number: 1, stack: ['#', 'S'], input: ['a', '#'], action: 'S -> a' },
        { number: 2, stack: ['#', 'a'], input: ['a', '#'], action: '匹配 a' },
        { number: 3, stack: ['#'], input: ['#'], action: '接受' },
      ],
    })
    const disabled = shallowRef(false)

    const scope = effectScope()
    const pb = scope.run(() => usePlayback({ trace, disabled }))!

    expect(pb.currentIndex.value).toBe(0)
    expect(pb.canStepPrev.value).toBe(false)
    expect(pb.canStepNext.value).toBe(true)

    pb.next()
    expect(pb.currentIndex.value).toBe(1)
    pb.last()
    expect(pb.currentIndex.value).toBe(2)
    expect(pb.canStepNext.value).toBe(false)
    pb.first()
    expect(pb.currentIndex.value).toBe(0)

    // 自动播放至末尾自动停止
    pb.setSpeed(350)
    pb.togglePlay()
    expect(pb.isPlaying.value).toBe(true)
    vi.advanceTimersByTime(350)
    expect(pb.currentIndex.value).toBe(1)
    vi.advanceTimersByTime(350)
    expect(pb.currentIndex.value).toBe(2)
    vi.advanceTimersByTime(350)
    expect(pb.isPlaying.value).toBe(false)

    // 播放中途快照过期（disabled=true）必须立刻停止定时器
    pb.first()
    pb.togglePlay()
    expect(pb.isPlaying.value).toBe(true)
    disabled.value = true
    vi.advanceTimersByTime(1000)
    expect(pb.isPlaying.value).toBe(false)
    expect(pb.currentIndex.value).toBe(0)

    // 作用域销毁清理定时任务
    disabled.value = false
    pb.togglePlay()
    scope.stop()
    expect(pb.isPlaying.value).toBe(false)
  })
})

describe('B5-3 LR(0) automaton graph layout & guards', () => {
  it('maps real LR(0) states, initial/accept/conflict flags, self-loops, and parallel edges accurately', () => {
    const lr0: LR0Result = {
      productions: [
        { left: "S'", right: ['S'] },
        { left: 'S', right: ['C', 'C'] },
        { left: 'C', right: ['c', 'C'] },
        { left: 'C', right: ['d'] },
      ],
      states: [
        [
          { production: 0, dot: 0 },
          { production: 1, dot: 0 },
        ],
        [{ production: 2, dot: 1 }],
        [{ production: 0, dot: 1 }],
      ],
      transitions: [
        { from: 0, symbol: 'c', to: 1 },
        { from: 0, symbol: 'S', to: 2 },
        { from: 1, symbol: 'c', to: 1 }, // 自环
        { from: 1, symbol: 'a', to: 2 }, // 平行边 1
        { from: 1, symbol: 'b', to: 2 }, // 平行边 2
      ],
      action: {
        '0': { c: ['s1'] },
        '1': { c: ['s1', 'r2'] }, // 冲突态
        '2': { '#': ['acc'] },
      },
      goto: { '0': { S: 2 } },
      conflicts: ['ACTION[1,c]: [s1 r2]'],
      valid: false,
    }

    const graph = buildAutomatonGraph(lr0)
    expect(graph.nodes.map((n) => n.id)).toEqual([0, 1, 2])
    expect(graph.nodes[0].isInitial).toBe(true)
    expect(graph.nodes[1].hasConflict).toBe(true)
    expect(graph.nodes[2].isAccept).toBe(true)

    const selfLoop = graph.edges.find((e) => e.from === 1 && e.to === 1)
    expect(selfLoop?.isSelfLoop).toBe(true)
    expect(selfLoop?.label).toBe('c')

    const parallel = graph.edges.find((e) => e.from === 1 && e.to === 2)
    expect(parallel?.symbols).toEqual(['a', 'b'])
    expect(parallel?.label).toBe('a, b')
  })

  it('activates large-graph and hard-limit guards for oversized state counts', () => {
    const makeResult = (n: number): LR0Result => ({
      productions: [{ left: "S'", right: ['S'] }],
      states: Array.from({ length: n }, () => [{ production: 0, dot: 0 }]),
      transitions: [],
      action: {},
      goto: {},
      conflicts: [],
      valid: true,
    })

    expect(buildAutomatonGraph(makeResult(AUTOMATON_LARGE_THRESHOLD + 1)).isLargeGraph).toBe(true)
    expect(buildAutomatonGraph(makeResult(AUTOMATON_HARD_LIMIT + 1)).tooLargeToRender).toBe(true)
  })
})

describe('B5-4 Algorithm data linkage & B5-2 layout behaviors', () => {
  afterEach(() => {
    vi.unstubAllGlobals()
  })

  it('links active StepMeta highlights in LL(1), Operator, and LR(0) views', async () => {
    // LL(1)
    const gLL: Grammar = {
      start: 'E',
      nonterminals: ['E'],
      terminals: ['id'],
      productions: [{ left: 'E', right: ['id'] }],
    }
    const rLL: LL1Result = {
      first: { E: { id: true } },
      follow: { E: { '#': true } },
      select: [{ id: true }],
      table: { E: { id: [0] } },
      conflicts: [],
      isLL1: true,
    }
    const wLL = mount(LL1ResultView, {
      props: {
        grammar: gLL,
        result: rLL,
        activeMeta: { kind: 'expand', nonterminal: 'E', terminal: 'id', production: 0 },
      },
    })
    expect(wLL.get('[data-testid="ll1-cell-E-id"]').classes()).toContain('cell-active-link')

    // Operator
    const gOp: Grammar = {
      start: 'E',
      nonterminals: ['E'],
      terminals: ['id'],
      productions: [{ left: 'E', right: ['id'] }],
    }
    const rOp: OperatorResult = {
      firstVT: { E: { id: true } },
      lastVT: { E: { id: true } },
      table: { '#': { id: ['<'], '#': ['='] }, id: { '#': ['>'] } },
      conflicts: [],
      errors: [],
      valid: true,
    }
    const wOp = mount(OperatorResultView, {
      props: {
        grammar: gOp,
        result: rOp,
        activeMeta: { kind: 'shift', leftTerminal: '#', rightTerminal: 'id', relation: '<' },
      },
    })
    expect(wOp.get('[data-testid="op-cell-#-id"]').classes()).toContain('cell-active-link')

    // LR(0) 点击节点联动 Inspector & ACTION/GOTO 表
    const gLR: Grammar = {
      start: 'S',
      nonterminals: ['S'],
      terminals: ['a'],
      productions: [{ left: 'S', right: ['a'] }],
    }
    const rLR: LR0Result = {
      productions: [
        { left: "S'", right: ['S'] },
        { left: 'S', right: ['a'] },
      ],
      states: [[{ production: 0, dot: 0 }], [{ production: 1, dot: 1 }]],
      transitions: [{ from: 0, symbol: 'a', to: 1 }],
      action: { '0': { a: ['s1'] }, '1': { '#': ['r1'] } },
      goto: { '0': { S: 1 } },
      conflicts: [],
      valid: true,
    }
    const wLR = mount(LR0ResultView, {
      props: {
        grammar: gLR,
        result: rLR,
        activeMeta: { kind: 'shift', state: 0, nextState: 1, terminal: 'a', transitionSymbol: 'a', actionCode: 's1' },
      },
    })
    await wLR.get('[data-testid="lr0-node-1"]').trigger('click')
    expect(wLR.get('[data-testid="lr0-state-inspector"]').text()).toContain('状态 I1')
    expect(wLR.get('[data-testid="lr0-action-0-a"]').classes()).toContain('cell-active-link')
  })

  it('supports collapsing left pane and hides trace pane automatically in transform mode', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockImplementation((url: string) => {
        if (url === '/api/health') {
          return Promise.resolve(
            new Response(JSON.stringify({ status: 'ok' }), {
              status: 200,
              headers: { 'Content-Type': 'application/json' },
            }),
          )
        }
        return Promise.resolve(
          new Response(
            JSON.stringify({
              grammar: {
                start: 'E',
                nonterminals: ['E'],
                terminals: ['id'],
                productions: [{ left: 'E', right: ['id'] }],
              },
              result: {
                grammar: {
                  start: 'E',
                  nonterminals: ['E'],
                  terminals: ['id'],
                  productions: [{ left: 'E', right: ['id'] }],
                },
                steps: ['文法不存在左递归，无需变换'],
                leftRecursive: [],
                leftFactored: false,
              },
            }),
            { status: 200, headers: { 'Content-Type': 'application/json' } },
          ),
        )
      }),
    )

    const wrapper = mount(WorkbenchView)
    expect(wrapper.find('[data-testid="left-pane"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="trace-panel"]').exists()).toBe(true)

    // 折叠左侧编辑区
    await wrapper.get('[data-testid="left-collapse-btn"]').trigger('click')
    expect(wrapper.find('[data-testid="left-collapsed-rail"]').exists()).toBe(true)
    await wrapper.get('[data-testid="left-expand-btn"]').trigger('click')
    expect(wrapper.find('[data-testid="left-pane"]').exists()).toBe(true)

    // 切换至左递归消除时，自动隐藏无意义的轨迹区域
    await wrapper.get('[data-testid="method-left-recursion"]').trigger('click')
    expect(wrapper.find('[data-testid="trace-panel"]').exists()).toBe(false)
  })
})
