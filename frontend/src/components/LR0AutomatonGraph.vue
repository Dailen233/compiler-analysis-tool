<script setup lang="ts">
import { computed, onMounted, onUnmounted, shallowRef, useTemplateRef, watch } from 'vue'
import { AlertTriangle, Maximize2, RotateCcw, ZoomIn, ZoomOut } from '@lucide/vue'
import type { LR0Result, StepMeta } from '../types/api'
import {
  AUTOMATON_HARD_LIMIT,
  AUTOMATON_LARGE_THRESHOLD,
  buildAutomatonGraph,
  type AutomatonEdge,
} from '../utils/automatonLayout'

const props = defineProps<{
  result: LR0Result
  selectedStateId: number | null
  activeMeta?: StepMeta | null
  nonterminals: string[]
}>()

const emit = defineEmits<{
  selectState: [stateId: number]
  openTableFallback: []
}>()

const viewportRef = useTemplateRef<HTMLDivElement>('viewport')

const scale = shallowRef(1)
const panX = shallowRef(0)
const panY = shallowRef(0)
const isPanning = shallowRef(false)
const forceRenderLarge = shallowRef(false)
const selectedEdge = shallowRef<AutomatonEdge | null>(null)

let dragStartX = 0
let dragStartY = 0
let dragOriginX = 0
let dragOriginY = 0

const ntSet = computed(() => new Set(props.nonterminals))
const graph = computed(() => buildAutomatonGraph(props.result))

const shouldShowGraph = computed(() => {
  if (graph.value.tooLargeToRender) return false
  if (graph.value.isLargeGraph && !forceRenderLarge.value) return false
  return graph.value.nodes.length > 0
})

// 回放实时激活的边（移进: state --sym--> nextState；归约: gotoFromState --nonterminal--> nextState）
const activeTransitionEdge = computed<{ from: number; to: number; symbol: string; kind: string } | null>(() => {
  const meta = props.activeMeta
  if (!meta) return null
  if (meta.kind === 'shift' && meta.state !== undefined && meta.nextState !== undefined && meta.transitionSymbol) {
    return { from: meta.state, to: meta.nextState, symbol: meta.transitionSymbol, kind: 'shift' }
  }
  if (
    meta.kind === 'reduce' &&
    meta.gotoFromState !== undefined &&
    meta.nextState !== undefined &&
    meta.transitionSymbol
  ) {
    return { from: meta.gotoFromState, to: meta.nextState, symbol: meta.transitionSymbol, kind: 'reduce' }
  }
  return null
})

function isEdgeActive(edge: AutomatonEdge): boolean {
  const act = activeTransitionEdge.value
  if (!act) return false
  return edge.from === act.from && edge.to === act.to && edge.symbols.includes(act.symbol)
}

function isNonterminalEdge(edge: AutomatonEdge): boolean {
  return edge.symbols.every((sym) => ntSet.value.has(sym))
}

function fitView() {
  const el = viewportRef.value
  const g = graph.value
  if (!el || g.width <= 0 || g.height <= 0) {
    scale.value = 1
    panX.value = 0
    panY.value = 0
    return
  }
  const rect = el.getBoundingClientRect()
  if (rect.width <= 0 || rect.height <= 0) return
  const pad = 24
  const nextScale = Math.min(
    1.15,
    Math.max(0.35, Math.min((rect.width - pad * 2) / g.width, (rect.height - pad * 2) / g.height)),
  )
  scale.value = Number(nextScale.toFixed(2))
  panX.value = Math.round((rect.width - g.width * scale.value) / 2)
  panY.value = Math.round((rect.height - g.height * scale.value) / 2)
}

function resetView() {
  scale.value = 1
  panX.value = 16
  panY.value = 16
}

function zoomAtPoint(delta: number, anchorX?: number, anchorY?: number) {
  const el = viewportRef.value
  const oldScale = scale.value
  const nextScale = Number(Math.min(2.2, Math.max(0.3, oldScale + delta)).toFixed(2))
  if (nextScale === oldScale) return
  if (el) {
    const rect = el.getBoundingClientRect()
    const cx = anchorX ?? rect.width / 2
    const cy = anchorY ?? rect.height / 2
    const ratio = nextScale / oldScale
    panX.value = Math.round(cx - (cx - panX.value) * ratio)
    panY.value = Math.round(cy - (cy - panY.value) * ratio)
  }
  scale.value = nextScale
}

function zoomBy(delta: number) {
  zoomAtPoint(delta)
}

function onWheel(event: WheelEvent) {
  event.preventDefault()
  const el = viewportRef.value
  const rect = el?.getBoundingClientRect()
  const localX = rect ? event.clientX - rect.left : undefined
  const localY = rect ? event.clientY - rect.top : undefined
  const delta = event.deltaY < 0 ? 0.12 : -0.12
  zoomAtPoint(delta, localX, localY)
}

function onPointerDown(event: PointerEvent) {
  const target = event.target as HTMLElement | null
  if (target?.closest('[data-graph-interactive="true"]')) return
  isPanning.value = true
  dragStartX = event.clientX
  dragStartY = event.clientY
  dragOriginX = panX.value
  dragOriginY = panY.value
  ;(event.currentTarget as HTMLElement).setPointerCapture(event.pointerId)
}

function onPointerMove(event: PointerEvent) {
  if (!isPanning.value) return
  panX.value = dragOriginX + (event.clientX - dragStartX)
  panY.value = dragOriginY + (event.clientY - dragStartY)
}

function onPointerUp(event: PointerEvent) {
  if (!isPanning.value) return
  isPanning.value = false
  try {
    ;(event.currentTarget as HTMLElement).releasePointerCapture(event.pointerId)
  } catch {
    // ignore
  }
}

function onNodeClick(stateId: number) {
  selectedEdge.value = null
  emit('selectState', stateId)
}

function onEdgeClick(edge: AutomatonEdge) {
  selectedEdge.value = edge
  emit('selectState', edge.from)
}

watch(
  () => props.result,
  () => {
    selectedEdge.value = null
    forceRenderLarge.value = false
    requestAnimationFrame(() => fitView())
  },
)

let resizeObserver: ResizeObserver | null = null

onMounted(() => {
  requestAnimationFrame(() => fitView())
  if (typeof ResizeObserver !== 'undefined' && viewportRef.value) {
    resizeObserver = new ResizeObserver(() => {
      if (!isPanning.value) {
        fitView()
      }
    })
    resizeObserver.observe(viewportRef.value)
  }
})

onUnmounted(() => {
  resizeObserver?.disconnect()
  resizeObserver = null
})
</script>

<template>
  <div class="automaton-shell" data-testid="lr0-automaton">
    <div class="automaton-toolbar">
      <div class="toolbar-meta">
        <span class="meta-pill mono">{{ result.states.length }} 状态 · {{ result.transitions.length }} 转换边</span>
        <span class="legend-item"><i class="dot dot-init" />初始 I0</span>
        <span class="legend-item"><i class="dot dot-acc" />接受态</span>
        <span class="legend-item"><i class="dot dot-next" />目标态</span>
        <span class="legend-item"><i class="dot dot-warn" />冲突态</span>
        <span class="legend-item"><i class="line-sample solid" />终结符</span>
        <span class="legend-item"><i class="line-sample dashed" />GOTO</span>
      </div>

      <div class="toolbar-controls">
        <span class="zoom-text mono">{{ Math.round(scale * 100) }}%</span>
        <button type="button" class="ctrl-btn" title="缩小" data-testid="graph-zoom-out" @click="zoomBy(-0.15)">
          <ZoomOut :size="14" />
        </button>
        <button type="button" class="ctrl-btn" title="放大" data-testid="graph-zoom-in" @click="zoomBy(0.15)">
          <ZoomIn :size="14" />
        </button>
        <button type="button" class="ctrl-btn" title="适应画布" data-testid="graph-fit" @click="fitView">
          <Maximize2 :size="13" />
        </button>
        <button type="button" class="ctrl-btn" title="重置视图" data-testid="graph-reset" @click="resetView">
          <RotateCcw :size="13" />
        </button>
      </div>
    </div>

    <!-- 大规模文法渲染保护 -->
    <div v-if="!shouldShowGraph" class="large-guard">
      <AlertTriangle :size="18" />
      <p class="guard-title">
        {{
          graph.tooLargeToRender
            ? `当前 LR(0) 自动机包含 ${result.states.length} 个状态（超过拓扑图渲染上限 ${AUTOMATON_HARD_LIMIT}）`
            : `当前 LR(0) 自动机包含 ${result.states.length} 个状态（超过常规拓扑建议阈值 ${AUTOMATON_LARGE_THRESHOLD}）`
        }}
      </p>
      <p class="guard-desc">为保障流畅交互，建议使用「状态转换明细表」与「ACTION / GOTO 表」查看完整状态机。</p>
      <div class="guard-actions">
        <button type="button" class="guard-btn primary" @click="emit('openTableFallback')">
          切换至状态转换明细表
        </button>
        <button
          v-if="!graph.tooLargeToRender"
          type="button"
          class="guard-btn"
          @click="forceRenderLarge = true"
        >
          仍渲染拓扑图
        </button>
      </div>
    </div>

    <!-- 交互式 SVG 拓扑画布 -->
    <div
      v-else
      ref="viewport"
      class="graph-viewport"
      :class="{ 'is-panning': isPanning }"
      @wheel="onWheel"
      @pointerdown="onPointerDown"
      @pointermove="onPointerMove"
      @pointerup="onPointerUp"
    >
      <svg class="graph-svg" width="100%" height="100%">
        <defs>
          <marker id="arrow-default" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="6" markerHeight="6" orient="auto-start-reverse">
            <path d="M 0 1.5 L 10 5 L 0 8.5 z" fill="var(--text-muted)" />
          </marker>
          <marker id="arrow-goto" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="6" markerHeight="6" orient="auto-start-reverse">
            <path d="M 0 1.5 L 10 5 L 0 8.5 z" fill="var(--reduce-text)" />
          </marker>
          <marker id="arrow-active-shift" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="7" markerHeight="7" orient="auto-start-reverse">
            <path d="M 0 1 L 10 5 L 0 9 z" fill="var(--shift-text)" />
          </marker>
          <marker id="arrow-active-reduce" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="7" markerHeight="7" orient="auto-start-reverse">
            <path d="M 0 1 L 10 5 L 0 9 z" fill="var(--reduce-text)" />
          </marker>
          <marker id="arrow-selected" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="7" markerHeight="7" orient="auto-start-reverse">
            <path d="M 0 1 L 10 5 L 0 9 z" fill="var(--accent)" />
          </marker>
        </defs>

        <g :transform="`translate(${panX}, ${panY}) scale(${scale})`">
          <!-- 初始状态 I0 入边指示箭头 -->
          <g v-if="graph.nodes[0]" class="init-arrow">
            <line
              :x1="graph.nodes[0].x - 42"
              :y1="graph.nodes[0].y + graph.nodes[0].height / 2"
              :x2="graph.nodes[0].x - 4"
              :y2="graph.nodes[0].y + graph.nodes[0].height / 2"
              stroke="var(--accent)"
              stroke-width="2"
              marker-end="url(#arrow-selected)"
            />
            <text
              :x="graph.nodes[0].x - 46"
              :y="graph.nodes[0].y + graph.nodes[0].height / 2 + 4"
              text-anchor="end"
              class="init-label"
            >
              Start
            </text>
          </g>

          <!-- 转换边 -->
          <g
            v-for="edge in graph.edges"
            :key="edge.id"
            class="edge-group"
            :class="{
              'is-active-shift': isEdgeActive(edge) && activeTransitionEdge?.kind === 'shift',
              'is-active-reduce': isEdgeActive(edge) && activeTransitionEdge?.kind === 'reduce',
              'is-selected': selectedEdge?.id === edge.id,
              'is-goto': isNonterminalEdge(edge),
            }"
            data-graph-interactive="true"
            :data-testid="`edge-${edge.from}-${edge.to}`"
            @click="onEdgeClick(edge)"
          >
            <!-- 透明宽点击命中区 -->
            <path :d="edge.path" fill="none" stroke="transparent" stroke-width="14" />
            <path
              :d="edge.path"
              fill="none"
              class="edge-path"
              :stroke-dasharray="isNonterminalEdge(edge) ? '5 3' : undefined"
              :marker-end="
                isEdgeActive(edge)
                  ? activeTransitionEdge?.kind === 'reduce'
                    ? 'url(#arrow-active-reduce)'
                    : 'url(#arrow-active-shift)'
                  : selectedEdge?.id === edge.id
                    ? 'url(#arrow-selected)'
                    : isNonterminalEdge(edge)
                      ? 'url(#arrow-goto)'
                      : 'url(#arrow-default)'
              "
            />
            <g :transform="`translate(${edge.labelX}, ${edge.labelY})`">
              <rect
                :x="-(edge.label.length * 4 + 10)"
                y="-10"
                :width="edge.label.length * 8 + 20"
                height="18"
                rx="4"
                class="edge-label-bg"
              />
              <text text-anchor="middle" y="3" class="edge-label-text">{{ edge.label }}</text>
            </g>
          </g>

          <!-- 状态节点 -->
          <g
            v-for="node in graph.nodes"
            :key="node.id"
            :transform="`translate(${node.x}, ${node.y})`"
            class="node-group"
            :class="{
              'is-selected': selectedStateId === node.id,
              'is-active': activeMeta?.state === node.id,
              'is-next': activeMeta?.nextState === node.id && activeMeta?.state !== node.id,
              'is-accept': node.isAccept,
              'is-conflict': node.hasConflict,
            }"
            data-graph-interactive="true"
            :data-testid="`lr0-node-${node.id}`"
            @click="onNodeClick(node.id)"
          >
            <rect
              v-if="node.isAccept"
              x="-4"
              y="-4"
              :width="node.width + 8"
              :height="node.height + 8"
              rx="10"
              class="node-accept-ring"
            />
            <rect :width="node.width" :height="node.height" rx="7" class="node-box" />
            <path
              :d="`M 0 24 L ${node.width} 24`"
              class="node-divider"
            />
            <text x="10" y="16" class="node-title">I{{ node.id }}</text>
            <text :x="node.width - 10" y="16" text-anchor="end" class="node-badge">
              {{
                activeMeta?.state === node.id
                  ? '当前'
                  : activeMeta?.nextState === node.id && activeMeta?.state !== node.id
                    ? '→目标'
                    : node.isAccept
                      ? 'ACC'
                      : node.hasConflict
                        ? '冲突'
                        : `${node.itemCount}项`
              }}
            </text>
            <text
              v-for="(line, idx) in node.previewLines"
              :key="idx"
              x="10"
              :y="40 + idx * 15"
              class="node-item-line"
            >
              {{ line }}
            </text>
          </g>
        </g>
      </svg>

      <!-- 悬浮转换边详情条 -->
      <div v-if="selectedEdge" class="edge-inspector" data-testid="edge-inspector">
        <span class="mono">
          <strong>I{{ selectedEdge.from }}</strong>
          →
          <strong>I{{ selectedEdge.to }}</strong>
          （符号：<code>{{ selectedEdge.label }}</code>
          {{ selectedEdge.isSelfLoop ? ' · 自环' : selectedEdge.isBackward ? ' · 回边' : '' }}）
        </span>
        <button type="button" class="close-edge" @click="selectedEdge = null">关闭</button>
      </div>
    </div>
  </div>
</template>

<style scoped>
.automaton-shell {
  display: flex;
  flex-direction: column;
  height: 100%;
  min-height: 320px;
  border: 1px solid var(--border-subtle);
  border-radius: var(--radius-md);
  background: var(--bg-surface);
  overflow: hidden;
}

.automaton-toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  padding: 6px 10px;
  background: var(--bg-subtle);
  border-bottom: 1px solid var(--border-subtle);
  flex-wrap: wrap;
}

.toolbar-meta {
  display: flex;
  align-items: center;
  gap: 10px;
  flex-wrap: wrap;
  font-size: 11.5px;
  color: var(--text-muted);
}

.meta-pill {
  color: var(--text-secondary);
  font-weight: 500;
}

.legend-item {
  display: inline-flex;
  align-items: center;
  gap: 4px;
}

.dot {
  width: 7px;
  height: 7px;
  border-radius: 999px;
  display: inline-block;
}

.dot-init {
  background: var(--accent);
}

.dot-acc {
  background: var(--ok-text);
}

.dot-next {
  background: var(--shift-text);
}

.dot-warn {
  background: var(--warn-text);
}

.line-sample {
  width: 14px;
  height: 0;
  border-top: 1.5px solid var(--text-muted);
  display: inline-block;
}

.line-sample.dashed {
  border-top-style: dashed;
  border-top-color: var(--reduce-text);
}

.toolbar-controls {
  display: flex;
  align-items: center;
  gap: 4px;
}

.zoom-text {
  font-size: 11.5px;
  color: var(--text-muted);
  margin-right: 4px;
}

.ctrl-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 26px;
  height: 26px;
  border-radius: var(--radius-sm);
  border: 1px solid var(--border-subtle);
  background: var(--bg-surface);
  color: var(--text-secondary);
  cursor: pointer;
}

.ctrl-btn:hover {
  background: var(--bg-hover);
  color: var(--text-primary);
}

.graph-viewport {
  position: relative;
  flex: 1;
  min-height: 280px;
  overflow: hidden;
  cursor: grab;
  background-color: var(--bg-code);
  background-image: radial-gradient(var(--border-subtle) 1px, transparent 1px);
  background-size: 18px 18px;
  user-select: none;
}

.graph-viewport.is-panning {
  cursor: grabbing;
}

.graph-svg {
  display: block;
}

.init-label {
  font-family: var(--font-mono);
  font-size: 10.5px;
  fill: var(--accent);
  font-weight: 600;
}

.edge-group {
  cursor: pointer;
}

.edge-path {
  stroke: var(--text-muted);
  stroke-width: 1.4;
  transition: stroke 150ms ease, stroke-width 150ms ease;
}

.edge-group.is-goto .edge-path {
  stroke: var(--reduce-text);
  opacity: 0.78;
}

.edge-group:hover .edge-path,
.edge-group.is-selected .edge-path {
  stroke: var(--accent);
  stroke-width: 2.2;
  opacity: 1;
}

.edge-group.is-active-shift .edge-path {
  stroke: var(--shift-text);
  stroke-width: 2.6;
  opacity: 1;
}

.edge-group.is-active-reduce .edge-path {
  stroke: var(--reduce-text);
  stroke-width: 2.6;
  opacity: 1;
}

.edge-label-bg {
  fill: var(--bg-surface);
  stroke: var(--border-subtle);
  stroke-width: 1;
}

.edge-group.is-selected .edge-label-bg {
  fill: var(--accent-soft);
  stroke: var(--accent);
}

.edge-group.is-active-shift .edge-label-bg {
  fill: var(--shift-bg);
  stroke: var(--shift-text);
}

.edge-group.is-active-reduce .edge-label-bg {
  fill: var(--reduce-bg);
  stroke: var(--reduce-text);
}

.edge-label-text {
  font-family: var(--font-mono);
  font-size: 11px;
  font-weight: 600;
  fill: var(--text-primary);
}

.node-group {
  cursor: pointer;
}

.node-box {
  fill: var(--bg-surface);
  stroke: var(--border-strong);
  stroke-width: 1.2;
  transition: stroke 150ms ease, fill 150ms ease;
}

.node-accept-ring {
  fill: none;
  stroke: var(--ok-text);
  stroke-width: 1.4;
  stroke-dasharray: 4 2;
}

.node-group.is-conflict .node-box {
  stroke: var(--warn-text);
}

.node-group:hover .node-box {
  stroke: var(--accent);
}

.node-group.is-selected .node-box {
  stroke: var(--accent);
  stroke-width: 2;
}

.node-group.is-active .node-box {
  fill: var(--accent-soft);
  stroke: var(--accent);
  stroke-width: 2.4;
}

.node-group.is-next .node-box {
  stroke: var(--shift-text);
  stroke-width: 2.2;
}

.node-group.is-next .node-badge {
  fill: var(--shift-text);
}

.node-group.is-active .node-badge {
  fill: var(--accent);
}

.node-divider {
  stroke: var(--border-subtle);
  stroke-width: 1;
}

.node-title {
  font-family: var(--font-mono);
  font-size: 12px;
  font-weight: 700;
  fill: var(--text-primary);
}

.node-badge {
  font-family: var(--font-mono);
  font-size: 10.5px;
  font-weight: 600;
  fill: var(--text-muted);
}

.node-group.is-accept .node-badge {
  fill: var(--ok-text);
}

.node-group.is-conflict .node-badge {
  fill: var(--warn-text);
}

.node-item-line {
  font-family: var(--font-mono);
  font-size: 11px;
  fill: var(--text-secondary);
}

.edge-inspector {
  position: absolute;
  left: 12px;
  bottom: 12px;
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 6px 10px;
  border-radius: var(--radius-md);
  border: 1px solid var(--border-strong);
  background: var(--bg-surface);
  box-shadow: var(--shadow-sm);
  font-size: 12px;
}

.close-edge {
  border: none;
  background: var(--bg-subtle);
  color: var(--text-secondary);
  padding: 2px 7px;
  border-radius: var(--radius-xs);
  cursor: pointer;
  font-size: 11.5px;
}

.large-guard {
  flex: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 8px;
  padding: 28px;
  text-align: center;
  color: var(--warn-text);
}

.guard-title {
  margin: 0;
  font-weight: 600;
  color: var(--text-primary);
}

.guard-desc {
  margin: 0;
  font-size: 12.5px;
  color: var(--text-muted);
}

.guard-actions {
  display: flex;
  gap: 8px;
  margin-top: 6px;
}

.guard-btn {
  padding: 6px 12px;
  border-radius: var(--radius-md);
  border: 1px solid var(--border-strong);
  background: var(--bg-surface);
  color: var(--text-primary);
  font-size: 12px;
  cursor: pointer;
}

.guard-btn.primary {
  background: var(--accent);
  border-color: var(--accent);
  color: #fff;
}
</style>
