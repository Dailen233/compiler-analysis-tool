<script setup lang="ts">
import { computed, shallowRef, watch } from 'vue'
import { AlertTriangle, CheckCircle2 } from 'lucide-vue-next'
import LR0AutomatonGraph from './LR0AutomatonGraph.vue'
import {
  formatProduction,
  type Grammar,
  type LR0Item,
  type LR0Result,
  type StepMeta,
} from '../types/api'

const props = defineProps<{
  grammar: Grammar
  result: LR0Result
  activeMeta?: StepMeta | null
}>()

const activeTab = shallowRef<'automaton' | 'table' | 'items' | 'transitions'>('automaton')
const selectedStateId = shallowRef<number | null>(0)

const actionCols = computed(() => [...props.grammar.terminals, '#'])
const gotoCols = computed(() => props.grammar.nonterminals)

// 回放进行时自动同步聚焦当前状态
watch(
  () => props.activeMeta?.state,
  (state) => {
    if (typeof state === 'number') {
      selectedStateId.value = state
    }
  },
)

watch(
  () => props.result,
  () => {
    selectedStateId.value = props.result.states.length > 0 ? 0 : null
  },
)

const inspectedStateId = computed<number | null>(() => {
  if (selectedStateId.value !== null && selectedStateId.value < props.result.states.length) {
    return selectedStateId.value
  }
  return props.result.states.length > 0 ? 0 : null
})

const inspectedItems = computed<LR0Item[]>(() => {
  if (inspectedStateId.value === null) return []
  return props.result.states[inspectedStateId.value] ?? []
})

const inspectedOutgoing = computed(() => {
  if (inspectedStateId.value === null) return []
  return props.result.transitions.filter((t) => t.from === inspectedStateId.value)
})

function formatItem(item: LR0Item): { lhs: string; before: string; after: string } {
  const prod = props.result.productions[item.production]
  if (!prod) return { lhs: '?', before: '', after: '' }
  const before = prod.right.slice(0, item.dot).join(' ')
  const after = prod.right.slice(item.dot).join(' ')
  return { lhs: prod.left, before, after }
}

function actionCell(stateId: number, col: string): string[] {
  return props.result.action[String(stateId)]?.[col] ?? []
}

function gotoCell(stateId: number, col: string): number | undefined {
  return props.result.goto[String(stateId)]?.[col]
}

function actionClass(act: string): string {
  if (act === 'acc') return 'act-acc'
  if (act.startsWith('s')) return 'act-shift'
  if (act.startsWith('r')) return 'act-reduce'
  return ''
}

function isActiveActionCell(stateId: number, col: string): boolean {
  const m = props.activeMeta
  if (!m || m.state === undefined || !m.terminal) return false
  return m.state === stateId && m.terminal === col
}

function isActiveGotoCell(stateId: number, col: string): boolean {
  const m = props.activeMeta
  if (!m || m.kind !== 'reduce' || m.gotoFromState === undefined || !m.nonterminal) return false
  return m.gotoFromState === stateId && m.nonterminal === col
}
</script>

<template>
  <div class="lr0-view">
    <div class="view-bar">
      <div class="subtabs" role="tablist" aria-label="LR(0) 结果视图切换">
        <button
          type="button"
          role="tab"
          :aria-selected="activeTab === 'automaton'"
          :class="['subtab-btn', { 'is-active': activeTab === 'automaton' }]"
          data-testid="lr0-tab-automaton"
          @click="activeTab = 'automaton'"
        >
          自动机拓扑图
          <span class="subtab-count">{{ result.states.length }} 态</span>
        </button>
        <button
          type="button"
          role="tab"
          :aria-selected="activeTab === 'table'"
          :class="['subtab-btn', { 'is-active': activeTab === 'table' }]"
          data-testid="lr0-tab-table"
          @click="activeTab = 'table'"
        >
          ACTION / GOTO 表
          <span v-if="result.conflicts.length > 0" class="subtab-count">{{ result.conflicts.length }} 冲突</span>
        </button>
        <button
          type="button"
          role="tab"
          :aria-selected="activeTab === 'items'"
          :class="['subtab-btn', { 'is-active': activeTab === 'items' }]"
          data-testid="lr0-tab-items"
          @click="activeTab = 'items'"
        >
          项目集规范族
        </button>
        <button
          type="button"
          role="tab"
          :aria-selected="activeTab === 'transitions'"
          :class="['subtab-btn', { 'is-active': activeTab === 'transitions' }]"
          data-testid="lr0-tab-transitions"
          @click="activeTab = 'transitions'"
        >
          转换明细表
          <span class="subtab-count">{{ result.transitions.length }} 边</span>
        </button>
      </div>

      <span :class="['badge', result.valid ? 'badge-ok' : 'badge-warn']">
        <CheckCircle2 v-if="result.valid" :size="12" />
        <AlertTriangle v-else :size="12" />
        {{
          result.valid
            ? '无冲突 LR(0)'
            : result.error
              ? '自动机构建中止'
              : `${result.conflicts.length} 处冲突`
        }}
      </span>
    </div>

    <div v-if="result.error || result.conflicts.length > 0" class="diagnostic-box is-warn">
      <div v-if="result.error">{{ result.error }}</div>
      <ul v-if="result.conflicts.length > 0" class="conflict-list mono">
        <li v-for="(c, idx) in result.conflicts" :key="idx">{{ c }}</li>
      </ul>
    </div>

    <!-- 1. 自动机拓扑图 + 右侧精简状态检查器（点击节点实时联动项目集与表） -->
    <div v-show="activeTab === 'automaton'" class="automaton-layout">
      <div class="automaton-canvas-col">
        <LR0AutomatonGraph
          :result="result"
          :selected-state-id="inspectedStateId"
          :active-meta="activeMeta"
          :nonterminals="grammar.nonterminals"
          @select-state="selectedStateId = $event"
          @open-table-fallback="activeTab = 'transitions'"
        />
      </div>

      <aside v-if="inspectedStateId !== null" class="state-inspector" data-testid="lr0-state-inspector">
        <div class="inspector-head">
          <span class="mono"><strong>状态 I{{ inspectedStateId }}</strong></span>
          <span class="meta-hint">{{ inspectedItems.length }} 个项目</span>
        </div>

        <div class="inspector-section">
          <div class="inspector-label">项目集闭包</div>
          <ul class="item-list mono">
            <li v-for="(it, idx) in inspectedItems" :key="idx">
              <span class="item-lhs">{{ formatItem(it).lhs }}</span>
              <span class="item-arrow"> → </span>
              <span>{{ formatItem(it).before }}</span>
              <span class="item-dot">·</span>
              <span>{{ formatItem(it).after }}</span>
            </li>
          </ul>
        </div>

        <div class="inspector-section">
          <div class="inspector-label">出边转换 ({{ inspectedOutgoing.length }})</div>
          <div v-if="inspectedOutgoing.length > 0" class="outgoing-list">
            <button
              v-for="edge in inspectedOutgoing"
              :key="`${edge.from}-${edge.symbol}-${edge.to}`"
              type="button"
              class="outgoing-pill mono"
              @click="selectedStateId = edge.to"
            >
              <span>{{ edge.symbol }}</span>
              <span class="arrow-muted">→</span>
              <strong>I{{ edge.to }}</strong>
            </button>
          </div>
          <div v-else class="meta-hint">无出边（归约 / 接受态）</div>
        </div>

        <div class="inspector-footer">
          <button type="button" class="link-btn" @click="activeTab = 'table'">
            在 ACTION/GOTO 表中查看 I{{ inspectedStateId }} →
          </button>
        </div>
      </aside>
    </div>

    <!-- 2. ACTION / GOTO 表 -->
    <div v-show="activeTab === 'table'" class="section-block">
      <div class="section-title">
        <span>LR(0) ACTION / GOTO 分析表</span>
        <span class="meta-hint">
          <template v-if="activeMeta?.state !== undefined">
            当前步状态 <strong class="mono">I{{ activeMeta.state }}</strong>
            <template v-if="activeMeta.kind === 'reduce' && activeMeta.gotoFromState !== undefined">
              · GOTO[I{{ activeMeta.gotoFromState }}, {{ activeMeta.nonterminal }}] = I{{ activeMeta.nextState }}
            </template>
          </template>
          <template v-else>点击状态行可在项目集与自动机中同步选中</template>
        </span>
      </div>
      <div class="table-scroll">
        <table class="data-table lr-table">
          <thead>
            <tr>
              <th rowspan="2">状态</th>
              <th :colspan="actionCols.length" class="group-head">ACTION</th>
              <th :colspan="gotoCols.length" class="group-head">GOTO</th>
            </tr>
            <tr>
              <th v-for="col in actionCols" :key="'a-' + col">{{ col }}</th>
              <th v-for="col in gotoCols" :key="'g-' + col">{{ col }}</th>
            </tr>
          </thead>
          <tbody>
            <tr
              v-for="(_, stateId) in result.states"
              :key="stateId"
              :class="{ 'row-active-link': inspectedStateId === stateId }"
              :data-testid="`lr0-table-row-${stateId}`"
              @click="selectedStateId = stateId"
            >
              <td><strong>I{{ stateId }}</strong></td>
              <td
                v-for="col in actionCols"
                :key="'a-' + stateId + '-' + col"
                :class="{
                  'cell-conflict': actionCell(stateId, col).length > 1,
                  'cell-active-link': isActiveActionCell(stateId, col),
                  'cell-empty': actionCell(stateId, col).length === 0,
                }"
                :data-testid="`lr0-action-${stateId}-${col}`"
              >
                <template v-if="actionCell(stateId, col).length === 0">—</template>
                <template v-else>
                  <span
                    v-for="(act, idx) in actionCell(stateId, col)"
                    :key="act"
                    :class="actionCell(stateId, col).length === 1 ? actionClass(act) : ''"
                  >
                    {{ idx > 0 ? ' / ' : '' }}{{ act }}
                  </span>
                </template>
              </td>
              <td
                v-for="col in gotoCols"
                :key="'g-' + stateId + '-' + col"
                :class="{
                  'cell-active-link': isActiveGotoCell(stateId, col),
                  'cell-empty': gotoCell(stateId, col) === undefined,
                }"
                :data-testid="`lr0-goto-${stateId}-${col}`"
              >
                {{ gotoCell(stateId, col) ?? '—' }}
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>

    <!-- 3. 项目集规范族 + 增广产生式 -->
    <div v-show="activeTab === 'items'" class="items-tab-stack">
      <div class="section-block">
        <div class="section-title">
          <span>增广文法产生式</span>
          <span class="meta-hint">0 号为增广开始产生式</span>
        </div>
        <div class="prod-chips">
          <span
            v-for="(p, idx) in result.productions"
            :key="idx"
            :class="['token-chip', { 'prod-active': activeMeta?.production === idx }]"
          >
            <strong>[{{ idx }}]</strong> {{ formatProduction(p) }}
          </span>
        </div>
      </div>

      <div class="states-grid">
        <div
          v-for="(items, stateId) in result.states"
          :key="stateId"
          :class="['state-card', { 'is-selected': inspectedStateId === stateId }]"
          :data-testid="`lr0-item-card-${stateId}`"
          @click="selectedStateId = stateId"
        >
          <div class="state-card-head">
            <span class="mono"><strong>I{{ stateId }}</strong></span>
            <span class="meta-hint">{{ items.length }} 项</span>
          </div>
          <ul class="item-list mono">
            <li v-for="(it, idx) in items" :key="idx">
              <span class="item-lhs">{{ formatItem(it).lhs }}</span>
              <span class="item-arrow"> → </span>
              <span>{{ formatItem(it).before }}</span>
              <span class="item-dot">·</span>
              <span>{{ formatItem(it).after }}</span>
            </li>
          </ul>
        </div>
      </div>
    </div>

    <!-- 4. 状态转换明细表（完整备用表格视图） -->
    <div v-show="activeTab === 'transitions'" class="section-block">
      <div class="section-title">
        <span>状态转换明细表</span>
        <span class="meta-hint">共 {{ result.transitions.length }} 条真实转换边</span>
      </div>
      <div class="table-scroll">
        <table class="data-table">
          <thead>
            <tr>
              <th>源状态</th>
              <th>转换符号</th>
              <th>符号类型</th>
              <th>目标状态</th>
            </tr>
          </thead>
          <tbody>
            <tr
              v-for="(edge, idx) in result.transitions"
              :key="idx"
              :class="{
                'row-active-link':
                  (activeMeta?.kind === 'shift' &&
                    activeMeta.state === edge.from &&
                    activeMeta.nextState === edge.to &&
                    activeMeta.transitionSymbol === edge.symbol) ||
                  (activeMeta?.kind === 'reduce' &&
                    activeMeta.gotoFromState === edge.from &&
                    activeMeta.nextState === edge.to &&
                    activeMeta.transitionSymbol === edge.symbol),
              }"
              @click="selectedStateId = edge.from"
            >
              <td><strong>I{{ edge.from }}</strong></td>
              <td><span class="token-chip">{{ edge.symbol }}</span></td>
              <td class="meta-hint">
                {{ grammar.nonterminals.includes(edge.symbol) ? '非终结符 (GOTO)' : '终结符 (移进)' }}
              </td>
              <td><strong>I{{ edge.to }}</strong></td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>
  </div>
</template>

<style scoped>
.lr0-view {
  display: flex;
  flex-direction: column;
  gap: 12px;
  height: 100%;
  min-height: 0;
}

.view-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  flex-wrap: wrap;
}

.conflict-list {
  margin: 4px 0 0;
  padding-left: 18px;
  font-size: 12px;
}

.automaton-layout {
  display: grid;
  grid-template-columns: minmax(0, 1fr) 244px;
  gap: 12px;
  flex: 1;
  min-height: 320px;
}

.automaton-canvas-col {
  min-width: 0;
  min-height: 0;
}

.state-inspector {
  display: flex;
  flex-direction: column;
  gap: 12px;
  padding: 12px;
  border: 1px solid var(--border-subtle);
  border-radius: var(--radius-md);
  background: var(--bg-surface);
  overflow: auto;
}

.inspector-head {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding-bottom: 8px;
  border-bottom: 1px solid var(--border-subtle);
}

.inspector-section {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.inspector-label {
  font-size: 11.5px;
  font-weight: 600;
  color: var(--text-muted);
}

.outgoing-list {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}

.outgoing-pill {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  padding: 3px 8px;
  border-radius: var(--radius-sm);
  border: 1px solid var(--border-subtle);
  background: var(--bg-subtle);
  font-size: 11.5px;
  cursor: pointer;
}

.outgoing-pill:hover {
  border-color: var(--accent-border);
  background: var(--accent-soft);
  color: var(--accent);
}

.arrow-muted {
  color: var(--text-faint);
}

.inspector-footer {
  margin-top: auto;
  padding-top: 8px;
  border-top: 1px solid var(--border-subtle);
}

.link-btn {
  border: none;
  background: transparent;
  padding: 0;
  color: var(--accent);
  font-size: 12px;
  font-weight: 500;
  cursor: pointer;
}

.link-btn:hover {
  text-decoration: underline;
}

.items-tab-stack {
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.prod-chips {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}

.prod-active {
  background: var(--accent-soft);
  border-color: var(--accent);
  color: var(--accent);
}

.states-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(210px, 1fr));
  gap: 10px;
}

.state-card {
  border: 1px solid var(--border-subtle);
  border-radius: var(--radius-md);
  background: var(--bg-surface);
  overflow: hidden;
  cursor: pointer;
  transition: border-color 150ms ease;
}

.state-card:hover {
  border-color: var(--border-strong);
}

.state-card.is-selected {
  border-color: var(--accent);
  box-shadow: 0 0 0 1px var(--accent);
}

.state-card-head {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 5px 10px;
  background: var(--bg-subtle);
  border-bottom: 1px solid var(--border-subtle);
  font-size: 12px;
}

.item-list {
  list-style: none;
  margin: 0;
  padding: 8px 10px;
  font-size: 12px;
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.item-lhs {
  font-weight: 600;
  color: var(--cfg-nt);
}

.item-arrow {
  color: var(--text-faint);
}

.item-dot {
  color: var(--accent);
  font-weight: 700;
  margin: 0 2px;
}

.lr-table th,
.lr-table td {
  text-align: center;
  min-width: 48px;
}

.lr-table tbody tr {
  cursor: pointer;
}

.group-head {
  background: var(--bg-subtle);
  text-align: center !important;
}

.act-shift {
  color: var(--shift-text);
  font-weight: 600;
}

.act-reduce {
  color: var(--reduce-text);
  font-weight: 600;
}

.act-acc {
  color: var(--ok-text);
  font-weight: 700;
}

.meta-hint {
  font-weight: 400;
  color: var(--text-muted);
  font-size: 11.5px;
}

@media (max-width: 1180px) {
  .automaton-layout {
    grid-template-columns: 1fr;
  }
}
</style>
