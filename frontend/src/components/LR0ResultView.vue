<script setup lang="ts">
import { computed } from 'vue'
import { AlertTriangle, CheckCircle2 } from 'lucide-vue-next'
import { formatProduction, type Grammar, type LR0Item, type LR0Result } from '../types/api'

const props = defineProps<{
  grammar: Grammar
  result: LR0Result
}>()

const actionCols = computed(() => [...props.grammar.terminals, '#'])
const gotoCols = computed(() => props.grammar.nonterminals)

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
</script>

<template>
  <div class="result-stack">
    <div :class="['diagnostic-box', result.valid ? 'is-ok' : 'is-warn']">
      <div class="diag-header">
        <CheckCircle2 v-if="result.valid" :size="15" />
        <AlertTriangle v-else :size="15" />
        <strong>
          {{
            result.valid
              ? `LR(0) 自动机构建完成（${result.states.length} 个状态，无冲突）`
              : result.error
                ? `LR(0) 自动机构建中止：${result.error}`
                : `LR(0) 分析表存在 ${result.conflicts.length} 处冲突`
          }}
        </strong>
      </div>
      <ul v-if="result.conflicts.length > 0" class="conflict-list mono">
        <li v-for="(c, idx) in result.conflicts" :key="idx">{{ c }}</li>
      </ul>
    </div>

    <div class="section-block">
      <div class="section-title">
        <span>增广文法产生式</span>
        <span class="meta-hint">0 号为增广开始产生式</span>
      </div>
      <div class="prod-chips">
        <span v-for="(p, idx) in result.productions" :key="idx" class="token-chip">
          <strong>[{{ idx }}]</strong> {{ formatProduction(p) }}
        </span>
      </div>
    </div>

    <div class="section-block">
      <div class="section-title">
        <span>LR(0) 项目集规范族</span>
        <span class="meta-hint">{{ result.states.length }} 个状态 · {{ result.transitions.length }} 条转移边</span>
      </div>
      <div class="states-grid">
        <div v-for="(items, stateId) in result.states" :key="stateId" class="state-card">
          <div class="state-card-head">
            <span class="mono"><strong>I{{ stateId }}</strong></span>
            <span class="meta-hint">{{ items.length }} 项</span>
          </div>
          <ul class="item-list mono">
            <li v-for="(it, idx) in items" :key="idx">
              <span class="item-lhs">{{ formatItem(it).lhs }}</span>
              <span class="item-arrow"> -&gt; </span>
              <span>{{ formatItem(it).before }}</span>
              <span class="item-dot"> · </span>
              <span>{{ formatItem(it).after }}</span>
            </li>
          </ul>
        </div>
      </div>
    </div>

    <div class="section-block">
      <div class="section-title">
        <span>LR(0) ACTION / GOTO 分析表</span>
        <span class="meta-hint">蓝色 sN 移进 · 紫色 rN 归约 · 绿色 acc 接受</span>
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
            <tr v-for="(_, stateId) in result.states" :key="stateId">
              <td><strong>I{{ stateId }}</strong></td>
              <td
                v-for="col in actionCols"
                :key="'a-' + stateId + '-' + col"
                :class="{
                  'cell-conflict': actionCell(stateId, col).length > 1,
                  'cell-empty': actionCell(stateId, col).length === 0,
                }"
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
                :class="{ 'cell-empty': gotoCell(stateId, col) === undefined }"
              >
                {{ gotoCell(stateId, col) ?? '—' }}
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>
  </div>
</template>

<style scoped>
.result-stack {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.diag-header {
  display: flex;
  align-items: center;
  gap: 6px;
}

.conflict-list {
  margin: 6px 0 0;
  padding-left: 18px;
  font-size: 12px;
}

.meta-hint {
  font-weight: 400;
  color: var(--text-muted);
  font-size: 12px;
}

.prod-chips {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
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
  gap: 3px;
}

.item-lhs {
  font-weight: 600;
}

.item-arrow {
  color: var(--text-muted);
}

.item-dot {
  color: var(--accent);
  font-weight: 700;
}

.lr-table th,
.lr-table td {
  text-align: center;
  min-width: 48px;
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
</style>
