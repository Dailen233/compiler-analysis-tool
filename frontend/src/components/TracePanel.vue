<script setup lang="ts">
import { computed } from 'vue'
import {
  AlertTriangle,
  CheckCircle2,
  ChevronFirst,
  ChevronLast,
  ChevronLeft,
  ChevronRight,
  Play,
  XCircle,
} from 'lucide-vue-next'
import type { Trace } from '../types/api'

const props = defineProps<{
  trace?: Trace
  inputError?: string
  isTransform?: boolean
  loading?: boolean
}>()

const statusMeta = computed(() => {
  if (!props.trace) return null
  switch (props.trace.status) {
    case 'accepted':
      return {
        label: '已接受 (accepted)',
        badgeClass: 'badge-ok',
        icon: CheckCircle2,
      }
    case 'rejected':
      return {
        label: '已拒绝 (rejected)',
        badgeClass: 'badge-err',
        icon: XCircle,
      }
    default:
      return {
        label: '无法判定 (inconclusive)',
        badgeClass: 'badge-warn',
        icon: AlertTriangle,
      }
  }
})
</script>

<template>
  <section class="trace-panel" aria-label="语法分析过程与诊断">
    <div class="trace-header">
      <div class="trace-header-left">
        <span class="panel-heading">分析过程与诊断</span>
        <span
          v-if="statusMeta"
          :class="['badge', statusMeta.badgeClass]"
          data-testid="trace-status-badge"
        >
          <component :is="statusMeta.icon" :size="13" />
          {{ statusMeta.label }}
        </span>
        <span v-else-if="inputError" class="badge badge-err" data-testid="input-error-badge">
          <XCircle :size="13" />
          输入串词法错误
        </span>
        <span v-if="trace" class="step-count">共 {{ trace.steps.length }} 步</span>
      </div>

      <!-- B5 步进控制预留区（明确标注为下一阶段功能，保持禁用避免假交互） -->
      <div class="b5-controls" title="交互式单步回放与动画将在 B5 阶段提供">
        <span class="b5-label">步进回放 (B5)</span>
        <button type="button" class="step-btn" disabled aria-label="首步">
          <ChevronFirst :size="13" />
        </button>
        <button type="button" class="step-btn" disabled aria-label="上一步">
          <ChevronLeft :size="13" />
        </button>
        <button type="button" class="step-btn" disabled aria-label="播放">
          <Play :size="12" />
        </button>
        <button type="button" class="step-btn" disabled aria-label="下一步">
          <ChevronRight :size="13" />
        </button>
        <button type="button" class="step-btn" disabled aria-label="末步">
          <ChevronLast :size="13" />
        </button>
      </div>
    </div>

    <div class="trace-body">
      <div v-if="loading" class="trace-empty">正在执行语法分析...</div>

      <div v-else-if="isTransform" class="trace-empty">
        当前处于文法变换模式（左递归消除 / 左公因子提取），不生成符号串分析轨迹。可将改写后的文法载入编辑器并切换至 LL(1) 进行验证。
      </div>

      <div v-else-if="inputError" class="diagnostic-box is-error" data-testid="trace-input-error">
        <strong>输入符号串错误：</strong>{{ inputError }}
      </div>

      <template v-else-if="trace">
        <div
          v-if="trace.error"
          :class="['diagnostic-box', trace.status === 'rejected' ? 'is-error' : 'is-warn', 'trace-alert']"
          data-testid="trace-error-message"
        >
          <strong>{{ trace.status === 'rejected' ? '语法错误：' : '分析中止：' }}</strong>
          {{ trace.error }}
        </div>

        <div class="table-scroll trace-table-wrap">
          <table class="data-table">
            <thead>
              <tr>
                <th style="width: 60px">步数</th>
                <th>分析栈（栈底 → 栈顶）</th>
                <th>剩余输入（左端为当前符号）</th>
                <th>执行动作</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="step in trace.steps" :key="step.number">
                <td class="cell-empty">{{ step.number }}</td>
                <td>{{ step.stack.join(' ') }}</td>
                <td>{{ step.input.join(' ') }}</td>
                <td
                  :class="{
                    'action-ok': step.action === '接受',
                    'action-err': step.action.startsWith('拒绝:'),
                    'action-warn': step.action.startsWith('中止:'),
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
        点击左侧「运行分析」后，此处将展示逐步栈状态、剩余输入串及诊断信息。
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
  border-top: 1px solid var(--border-subtle);
}

.trace-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 8px 14px;
  background: var(--bg-subtle);
  border-bottom: 1px solid var(--border-subtle);
  flex-shrink: 0;
}

.trace-header-left {
  display: flex;
  align-items: center;
  gap: 10px;
  min-width: 0;
  flex-wrap: wrap;
}

.panel-heading {
  font-size: 12.5px;
  font-weight: 600;
  color: var(--text-primary);
}

.step-count {
  font-size: 12px;
  color: var(--text-muted);
}

.b5-controls {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  opacity: 0.55;
}

.b5-label {
  font-size: 11px;
  color: var(--text-muted);
  margin-right: 4px;
}

.step-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 24px;
  height: 24px;
  border-radius: var(--radius-sm);
  border: 1px solid var(--border-subtle);
  background: var(--bg-surface);
  color: var(--text-muted);
  cursor: not-allowed;
}

.trace-body {
  flex: 1;
  min-height: 0;
  overflow: auto;
  padding: 12px 14px;
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.trace-alert {
  flex-shrink: 0;
}

.trace-table-wrap {
  flex: 1;
  min-height: 0;
}

.trace-empty {
  color: var(--text-muted);
  font-size: 12.5px;
  padding: 16px 4px;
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
</style>
