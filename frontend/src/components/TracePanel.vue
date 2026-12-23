<script setup lang="ts">
import { computed, nextTick, useTemplateRef, watch } from 'vue'
import {
  AlertTriangle,
  CheckCircle2,
  ChevronDown,
  ChevronFirst,
  ChevronLast,
  ChevronLeft,
  ChevronRight,
  ChevronUp,
  Pause,
  Play,
  XCircle,
} from '@lucide/vue'
import { PLAYBACK_SPEED_OPTIONS, type PlaybackSpeed } from '../composables/usePlayback'
import type { Trace, TraceStep } from '../types/api'

const props = defineProps<{
  trace?: Trace
  inputError?: string
  loading?: boolean
  disabled?: boolean
  collapsed?: boolean
  currentIndex: number
  currentStep: TraceStep | null
  isPlaying: boolean
  speedMs: PlaybackSpeed
  canStepPrev: boolean
  canStepNext: boolean
}>()

const emit = defineEmits<{
  first: []
  prev: []
  next: []
  last: []
  togglePlay: []
  jumpTo: [index: number]
  setSpeed: [speed: PlaybackSpeed]
  toggleCollapse: []
}>()

const tableWrapRef = useTemplateRef<HTMLDivElement>('tableWrap')

const totalSteps = computed(() => props.trace?.steps.length ?? 0)

const statusMeta = computed(() => {
  if (!props.trace) return null
  switch (props.trace.status) {
    case 'accepted':
      return { label: '最终结论：已接受 (accepted)', badgeClass: 'badge-ok', icon: CheckCircle2 }
    case 'rejected':
      return { label: '最终结论：已拒绝 (rejected)', badgeClass: 'badge-err', icon: XCircle }
    default:
      return { label: '最终结论：无法判定 (inconclusive)', badgeClass: 'badge-warn', icon: AlertTriangle }
  }
})

function isHandleSlot(idx: number): boolean {
  const start = props.currentStep?.meta?.handleStart
  return typeof start === 'number' && idx >= start
}

function onSpeedChange(event: Event) {
  const value = Number((event.target as HTMLSelectElement).value) as PlaybackSpeed
  emit('setSpeed', value)
}

function onSliderInput(event: Event) {
  const value = Number((event.target as HTMLInputElement).value)
  emit('jumpTo', value)
}

// 当前步骤变化时，自动将对应表格行滚入可见区域
watch(
  () => props.currentIndex,
  async () => {
    await nextTick()
    const wrap = tableWrapRef.value
    if (!wrap) return
    const activeRow = wrap.querySelector<HTMLElement>('[data-active-step="true"]')
    activeRow?.scrollIntoView({ block: 'nearest', behavior: 'smooth' })
  },
)
</script>

<template>
  <section class="trace-panel" aria-label="语法分析过程与逐步回放" data-testid="trace-panel">
    <div class="trace-header">
      <div class="trace-header-left">
        <button
          type="button"
          class="collapse-toggle"
          :title="collapsed ? '展开分析过程' : '收起分析过程'"
          data-testid="trace-collapse-btn"
          @click="emit('toggleCollapse')"
        >
          <ChevronUp v-if="collapsed" :size="14" />
          <ChevronDown v-else :size="14" />
          <span class="panel-heading">分析轨迹与逐步回放</span>
        </button>

        <span
          v-if="statusMeta"
          :class="['badge', statusMeta.badgeClass]"
          data-testid="trace-status-badge"
        >
          <component :is="statusMeta.icon" :size="12" />
          {{ statusMeta.label }}
        </span>
        <span v-else-if="inputError" class="badge badge-err" data-testid="input-error-badge">
          <XCircle :size="12" />
          输入串词法错误
        </span>
        <span v-if="totalSteps > 0" class="step-counter mono" data-testid="playback-counter">
          回放：第 {{ currentIndex + 1 }} / {{ totalSteps }} 步
        </span>
      </div>

      <!-- 真实交互式逐步回放控制器 -->
      <div v-if="totalSteps > 0 && !collapsed" class="playback-controls" data-testid="playback-controls">
        <button
          type="button"
          class="step-btn"
          :disabled="disabled || !canStepPrev"
          title="第一步"
          data-testid="playback-first"
          @click="emit('first')"
        >
          <ChevronFirst :size="14" />
        </button>
        <button
          type="button"
          class="step-btn"
          :disabled="disabled || !canStepPrev"
          title="上一步 (←)"
          data-testid="playback-prev"
          @click="emit('prev')"
        >
          <ChevronLeft :size="14" />
        </button>
        <button
          type="button"
          class="step-btn is-play"
          :disabled="disabled"
          :title="isPlaying ? '暂停 (Space)' : '自动播放 (Space)'"
          data-testid="playback-play"
          @click="emit('togglePlay')"
        >
          <Pause v-if="isPlaying" :size="13" />
          <Play v-else :size="13" />
        </button>
        <button
          type="button"
          class="step-btn"
          :disabled="disabled || !canStepNext"
          title="下一步 (→)"
          data-testid="playback-next"
          @click="emit('next')"
        >
          <ChevronRight :size="14" />
        </button>
        <button
          type="button"
          class="step-btn"
          :disabled="disabled || !canStepNext"
          title="最后一步"
          data-testid="playback-last"
          @click="emit('last')"
        >
          <ChevronLast :size="14" />
        </button>

        <input
          v-if="totalSteps > 1"
          type="range"
          class="step-slider"
          :min="0"
          :max="totalSteps - 1"
          :value="currentIndex"
          :disabled="disabled"
          aria-label="回放进度条"
          data-testid="playback-slider"
          @input="onSliderInput"
        />

        <select
          id="playback-speed"
          name="playbackSpeed"
          class="speed-select mono"
          :value="speedMs"
          :disabled="disabled"
          aria-label="播放速度"
          data-testid="playback-speed"
          @change="onSpeedChange"
        >
          <option v-for="opt in PLAYBACK_SPEED_OPTIONS" :key="opt.value" :value="opt.value">
            {{ opt.label }}
          </option>
        </select>
      </div>
    </div>

    <div v-if="!collapsed" class="trace-body">
      <div v-if="loading" class="trace-empty">正在执行语法分析...</div>

      <div v-else-if="inputError" class="diagnostic-box is-error" data-testid="trace-input-error">
        <strong>输入串词法错误：</strong>{{ inputError }}
      </div>

      <template v-else-if="trace">
        <div
          v-if="trace.error"
          :class="['diagnostic-box', trace.status === 'rejected' ? 'is-error' : 'is-warn', 'trace-alert']"
          data-testid="trace-error-message"
        >
          <strong>{{ trace.status === 'rejected' ? '语法拒绝：' : '无法判定：' }}</strong>
          {{ trace.error }}
        </div>

        <!-- 当前步可视化状态条（执行动作前快照：栈 + 剩余输入 + 动作） -->
        <div v-if="currentStep" class="step-visual-strip" data-testid="step-visual-strip">
          <div class="vis-block">
            <span class="vis-label">分析栈（动作前 · 右端为栈顶）</span>
            <div class="chip-track mono">
              <span
                v-for="(sym, idx) in currentStep.stack"
                :key="`${idx}-${sym}`"
                :class="[
                  'vis-slot',
                  {
                    'is-top': idx === currentStep.stack.length - 1,
                    'is-handle': isHandleSlot(idx),
                  },
                ]"
              >
                {{ sym }}
              </span>
            </div>
          </div>

          <div class="vis-block">
            <span class="vis-label">剩余输入（左端为当前符号）</span>
            <div class="chip-track mono">
              <span
                v-for="(sym, idx) in currentStep.input"
                :key="`${idx}-${sym}`"
                :class="['vis-slot', { 'is-lookahead': idx === 0 }]"
              >
                {{ sym }}
              </span>
            </div>
          </div>

          <div class="vis-block vis-action-block">
            <span class="vis-label">本步动作</span>
            <div
              :class="[
                'vis-action-pill mono',
                {
                  'is-ok': currentStep.meta?.kind === 'accept',
                  'is-err': currentStep.meta?.kind === 'reject',
                  'is-warn': currentStep.meta?.kind === 'inconclusive',
                  'is-shift': currentStep.meta?.kind === 'shift' || currentStep.meta?.kind === 'match',
                  'is-reduce': currentStep.meta?.kind === 'reduce' || currentStep.meta?.kind === 'expand',
                },
              ]"
            >
              {{ currentStep.action }}
            </div>
          </div>
        </div>

        <!-- 轨迹步骤明细表 -->
        <div ref="tableWrap" class="table-scroll trace-table-wrap">
          <table class="data-table">
            <thead>
              <tr>
                <th style="width: 58px">步数</th>
                <th>分析栈（栈底 → 栈顶）</th>
                <th>剩余输入（左端为当前符号）</th>
                <th>执行动作</th>
              </tr>
            </thead>
            <tbody>
              <tr
                v-for="(step, idx) in trace.steps"
                :key="step.number"
                :class="{ 'row-active-link': idx === currentIndex }"
                :data-active-step="idx === currentIndex ? 'true' : undefined"
                :data-testid="`trace-row-${idx}`"
                @click="!disabled && emit('jumpTo', idx)"
              >
                <td class="cell-empty">{{ step.number }}</td>
                <td>{{ step.stack.join(' ') }}</td>
                <td>{{ step.input.join(' ') }}</td>
                <td
                  :class="{
                    'action-ok': step.meta?.kind === 'accept' || step.action === '接受',
                    'action-err': step.meta?.kind === 'reject' || step.action.startsWith('拒绝:'),
                    'action-warn': step.meta?.kind === 'inconclusive' || step.action.startsWith('中止:'),
                  }"
                >
                  {{ step.action }}
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </template>

      <div v-else class="trace-empty">
        运行分析后，此处将展示可逐步回放的分析栈、剩余输入串及诊断信息。
      </div>
    </div>
  </section>
</template>

<style scoped>
.trace-panel {
  display: flex;
  flex-direction: column;
  min-height: 0;
  height: 100%;
  background: var(--bg-surface);
}

.trace-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  padding: 6px 14px;
  background: var(--bg-subtle);
  border-bottom: 1px solid var(--border-subtle);
  flex-shrink: 0;
  flex-wrap: wrap;
}

.trace-header-left {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}

.collapse-toggle {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  border: none;
  background: transparent;
  padding: 2px 4px;
  border-radius: var(--radius-xs);
  color: var(--text-primary);
  cursor: pointer;
}

.collapse-toggle:hover {
  background: var(--bg-hover);
}

.panel-heading {
  font-size: 12.5px;
  font-weight: 600;
}

.step-counter {
  font-size: 11.5px;
  color: var(--text-muted);
}

.playback-controls {
  display: flex;
  align-items: center;
  gap: 4px;
}

.step-btn {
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

.step-btn:hover:not(:disabled) {
  background: var(--bg-hover);
  color: var(--text-primary);
  border-color: var(--border-strong);
}

.step-btn.is-play:not(:disabled) {
  background: var(--accent-soft);
  border-color: var(--accent-border);
  color: var(--accent);
}

.step-btn:disabled {
  opacity: 0.4;
  cursor: not-allowed;
}

.step-slider {
  width: 96px;
  accent-color: var(--accent);
  cursor: pointer;
  margin: 0 4px;
}

.speed-select {
  height: 26px;
  padding: 0 6px;
  border-radius: var(--radius-sm);
  border: 1px solid var(--border-subtle);
  background: var(--bg-surface);
  font-size: 11.5px;
  cursor: pointer;
}

.trace-body {
  flex: 1;
  min-height: 0;
  overflow: hidden;
  padding: 10px 14px;
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.trace-alert {
  flex-shrink: 0;
}

.step-visual-strip {
  display: grid;
  grid-template-columns: minmax(0, 1.3fr) minmax(0, 1fr) minmax(180px, 0.85fr);
  gap: 10px;
  padding: 8px 10px;
  border-radius: var(--radius-md);
  border: 1px solid var(--border-subtle);
  background: var(--bg-subtle);
  flex-shrink: 0;
}

.vis-block {
  display: flex;
  flex-direction: column;
  gap: 4px;
  min-width: 0;
}

.vis-label {
  font-size: 11px;
  color: var(--text-muted);
}

.chip-track {
  display: flex;
  align-items: center;
  gap: 4px;
  overflow-x: auto;
  padding-bottom: 2px;
}

.vis-slot {
  display: inline-flex;
  align-items: center;
  padding: 2px 7px;
  border-radius: var(--radius-xs);
  border: 1px solid var(--border-subtle);
  background: var(--bg-surface);
  font-size: 12px;
  white-space: nowrap;
}

.vis-slot.is-top {
  border-color: var(--accent);
  background: var(--accent-soft);
  color: var(--accent);
  font-weight: 700;
}

.vis-slot.is-handle {
  border-color: var(--warn-border);
  border-style: dashed;
  background: var(--warn-bg);
  color: var(--warn-text);
}

.vis-slot.is-lookahead {
  border-color: var(--shift-text);
  background: var(--shift-bg);
  color: var(--shift-text);
  font-weight: 700;
}

.vis-action-pill {
  padding: 3px 8px;
  border-radius: var(--radius-xs);
  border: 1px solid var(--border-subtle);
  background: var(--bg-surface);
  font-size: 12px;
  font-weight: 600;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.vis-action-pill.is-ok {
  color: var(--ok-text);
  background: var(--ok-bg);
  border-color: var(--ok-border);
}

.vis-action-pill.is-err {
  color: var(--err-text);
  background: var(--err-bg);
  border-color: var(--err-border);
}

.vis-action-pill.is-warn {
  color: var(--warn-text);
  background: var(--warn-bg);
  border-color: var(--warn-border);
}

.vis-action-pill.is-shift {
  color: var(--shift-text);
  background: var(--shift-bg);
  border-color: transparent;
}

.vis-action-pill.is-reduce {
  color: var(--reduce-text);
  background: var(--reduce-bg);
  border-color: transparent;
}

.trace-table-wrap {
  flex: 1;
  min-height: 0;
}

.trace-table-wrap tbody tr {
  cursor: pointer;
}

.trace-empty {
  color: var(--text-muted);
  font-size: 12.5px;
  padding: 12px 2px;
}

.action-ok {
  color: var(--ok-text);
  font-weight: 600;
}

.action-err {
  color: var(--err-text);
  font-weight: 600;
}

.action-warn {
  color: var(--warn-text);
  font-weight: 600;
}

@media (max-width: 960px) {
  .step-visual-strip {
    grid-template-columns: 1fr;
  }
}
</style>
