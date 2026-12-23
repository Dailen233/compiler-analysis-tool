<script setup lang="ts">
import { computed, shallowRef } from 'vue'
import { AlertTriangle, CheckCircle2 } from 'lucide-vue-next'
import {
  formatProduction,
  sortedSetKeys,
  type Grammar,
  type LL1Result,
  type StepMeta,
} from '../types/api'

const props = defineProps<{
  grammar: Grammar
  result: LL1Result
  activeMeta?: StepMeta | null
}>()

const emit = defineEmits<{
  locateNonterminal: [nt: string]
}>()

const activeTab = shallowRef<'table' | 'sets'>('table')

const tableCols = computed(() => [...props.grammar.terminals, '#'])

function cellIndices(nt: string, col: string): number[] {
  return props.result.table[nt]?.[col] ?? []
}

function isActiveCell(nt: string, col: string): boolean {
  const m = props.activeMeta
  if (!m || !m.nonterminal || !m.terminal) return false
  return m.nonterminal === nt && m.terminal === col
}

function isActiveProduction(idx: number): boolean {
  return props.activeMeta?.production === idx
}
</script>

<template>
  <div class="result-view">
    <div class="view-bar">
      <div class="subtabs" role="tablist" aria-label="LL(1) 结果视图切换">
        <button
          type="button"
          role="tab"
          :aria-selected="activeTab === 'table'"
          :class="['subtab-btn', { 'is-active': activeTab === 'table' }]"
          data-testid="ll1-tab-table"
          @click="activeTab = 'table'"
        >
          预测分析表 M[A, a]
          <span class="subtab-count">{{ result.conflicts.length > 0 ? `${result.conflicts.length} 冲突` : '无冲突' }}</span>
        </button>
        <button
          type="button"
          role="tab"
          :aria-selected="activeTab === 'sets'"
          :class="['subtab-btn', { 'is-active': activeTab === 'sets' }]"
          data-testid="ll1-tab-sets"
          @click="activeTab = 'sets'"
        >
          FIRST / FOLLOW / SELECT
          <span class="subtab-count">{{ grammar.nonterminals.length }} NT</span>
        </button>
      </div>

      <span :class="['badge', result.isLL1 ? 'badge-ok' : 'badge-warn']">
        <CheckCircle2 v-if="result.isLL1" :size="12" />
        <AlertTriangle v-else :size="12" />
        {{ result.isLL1 ? '满足 LL(1)' : '非 LL(1)' }}
      </span>
    </div>

    <div v-if="result.conflicts.length > 0" class="diagnostic-box is-warn">
      <div class="diag-title">冲突与约束诊断</div>
      <ul class="conflict-list mono">
        <li v-for="(c, idx) in result.conflicts" :key="idx">{{ c }}</li>
      </ul>
    </div>

    <!-- 预测分析表视图（默认首屏核心） -->
    <div v-show="activeTab === 'table'" class="section-block">
      <div class="section-title">
        <span>LL(1) 预测分析表 M[A, a]</span>
        <span class="meta-hint">
          <template v-if="activeMeta?.nonterminal && activeMeta?.terminal">
            回放联动：当前查表 <strong class="mono">M[{{ activeMeta.nonterminal }}, {{ activeMeta.terminal }}]</strong>
          </template>
          <template v-else>点击非终结符行头可在编辑器中定位对应产生式</template>
        </span>
      </div>
      <div class="table-scroll">
        <table class="data-table">
          <thead>
            <tr>
              <th>非终结符 \ 终结符</th>
              <th v-for="col in tableCols" :key="col">{{ col }}</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="nt in grammar.nonterminals" :key="nt">
              <td>
                <button type="button" class="nt-link mono" @click="emit('locateNonterminal', nt)">
                  {{ nt }}
                </button>
              </td>
              <td
                v-for="col in tableCols"
                :key="col"
                :class="{
                  'cell-conflict': cellIndices(nt, col).length > 1,
                  'cell-active-link': isActiveCell(nt, col),
                  'cell-empty': cellIndices(nt, col).length === 0,
                }"
                :data-testid="`ll1-cell-${nt}-${col}`"
              >
                <template v-if="cellIndices(nt, col).length === 0">—</template>
                <div v-else class="cell-lines">
                  <div v-for="pIdx in cellIndices(nt, col)" :key="pIdx">
                    [{{ pIdx }}] {{ formatProduction(grammar.productions[pIdx]) }}
                  </div>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>

    <!-- 集合视图 -->
    <div v-show="activeTab === 'sets'" class="sets-stack">
      <div class="section-block">
        <div class="section-title">
          <span>FIRST 与 FOLLOW 集合</span>
          <span class="meta-hint">{{ grammar.nonterminals.length }} 个非终结符</span>
        </div>
        <div class="table-scroll">
          <table class="data-table">
            <thead>
              <tr>
                <th>非终结符</th>
                <th>FIRST</th>
                <th>FOLLOW</th>
              </tr>
            </thead>
            <tbody>
              <tr
                v-for="nt in grammar.nonterminals"
                :key="nt"
                :class="{ 'row-active-link': activeMeta?.nonterminal === nt }"
              >
                <td>
                  <button type="button" class="nt-link mono" @click="emit('locateNonterminal', nt)">
                    {{ nt }}
                  </button>
                </td>
                <td>
                  <span v-for="sym in sortedSetKeys(result.first[nt])" :key="sym" class="token-chip">
                    {{ sym }}
                  </span>
                  <span v-if="sortedSetKeys(result.first[nt]).length === 0" class="cell-empty">∅</span>
                </td>
                <td>
                  <span v-for="sym in sortedSetKeys(result.follow[nt])" :key="sym" class="token-chip">
                    {{ sym }}
                  </span>
                  <span v-if="sortedSetKeys(result.follow[nt]).length === 0" class="cell-empty">∅</span>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>

      <div class="section-block">
        <div class="section-title">
          <span>SELECT 集合与产生式编号</span>
          <span class="meta-hint">{{ grammar.productions.length }} 条产生式</span>
        </div>
        <div class="table-scroll">
          <table class="data-table">
            <thead>
              <tr>
                <th>编号</th>
                <th>产生式</th>
                <th>SELECT</th>
              </tr>
            </thead>
            <tbody>
              <tr
                v-for="(prod, idx) in grammar.productions"
                :key="idx"
                :class="{ 'row-active-link': isActiveProduction(idx) }"
              >
                <td class="cell-empty">#{{ idx }}</td>
                <td>{{ formatProduction(prod) }}</td>
                <td>
                  <span v-for="sym in sortedSetKeys(result.select[idx])" :key="sym" class="token-chip">
                    {{ sym }}
                  </span>
                  <span v-if="sortedSetKeys(result.select[idx]).length === 0" class="cell-empty">∅</span>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.result-view {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.view-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  flex-wrap: wrap;
}

.diag-title {
  font-weight: 600;
  margin-bottom: 4px;
}

.conflict-list {
  margin: 0;
  padding-left: 18px;
  font-size: 12px;
}

.sets-stack {
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.meta-hint {
  font-weight: 400;
  color: var(--text-muted);
}

.nt-link {
  border: none;
  background: transparent;
  padding: 0;
  font-weight: 700;
  color: var(--cfg-nt);
  cursor: pointer;
}

.nt-link:hover {
  text-decoration: underline;
}

.cell-lines {
  display: flex;
  flex-direction: column;
  gap: 2px;
}
</style>
