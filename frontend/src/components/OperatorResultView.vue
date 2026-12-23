<script setup lang="ts">
import { computed, shallowRef } from 'vue'
import { AlertTriangle, CheckCircle2, XCircle } from 'lucide-vue-next'
import { sortedSetKeys, type Grammar, type OperatorResult, type StepMeta } from '../types/api'

const props = defineProps<{
  grammar: Grammar
  result: OperatorResult
  activeMeta?: StepMeta | null
}>()

const activeTab = shallowRef<'matrix' | 'sets'>('matrix')
const symbols = computed(() => [...props.grammar.terminals, '#'])

function cellRels(row: string, col: string): string[] {
  return props.result.table[row]?.[col] ?? []
}

function isActiveCell(row: string, col: string): boolean {
  const m = props.activeMeta
  if (!m || !m.leftTerminal || !m.rightTerminal) return false
  return m.leftTerminal === row && m.rightTerminal === col
}
</script>

<template>
  <div class="result-view">
    <div class="view-bar">
      <div class="subtabs" role="tablist" aria-label="算符优先结果视图切换">
        <button
          type="button"
          role="tab"
          :aria-selected="activeTab === 'matrix'"
          :class="['subtab-btn', { 'is-active': activeTab === 'matrix' }]"
          data-testid="op-tab-matrix"
          @click="activeTab = 'matrix'"
        >
          算符优先关系表
          <span class="subtab-count">{{ symbols.length }}×{{ symbols.length }}</span>
        </button>
        <button
          type="button"
          role="tab"
          :aria-selected="activeTab === 'sets'"
          :class="['subtab-btn', { 'is-active': activeTab === 'sets' }]"
          data-testid="op-tab-sets"
          @click="activeTab = 'sets'"
        >
          FIRSTVT / LASTVT
          <span class="subtab-count">{{ grammar.nonterminals.length }} NT</span>
        </button>
      </div>

      <span
        :class="[
          'badge',
          result.valid ? 'badge-ok' : result.errors.length > 0 ? 'badge-err' : 'badge-warn',
        ]"
      >
        <CheckCircle2 v-if="result.valid" :size="12" />
        <XCircle v-else-if="result.errors.length > 0" :size="12" />
        <AlertTriangle v-else :size="12" />
        {{
          result.valid
            ? '有效算符优先文法'
            : result.errors.length > 0
              ? '非算符文法'
              : `${result.conflicts.length} 处优先冲突`
        }}
      </span>
    </div>

    <div
      v-if="result.errors.length > 0 || result.conflicts.length > 0"
      :class="['diagnostic-box', result.errors.length > 0 ? 'is-error' : 'is-warn']"
    >
      <ul v-if="result.errors.length > 0" class="diag-list mono">
        <li v-for="(err, idx) in result.errors" :key="idx">{{ err }}</li>
      </ul>
      <ul v-if="result.conflicts.length > 0" class="diag-list mono">
        <li v-for="(c, idx) in result.conflicts" :key="idx">{{ c }}</li>
      </ul>
    </div>

    <div v-show="activeTab === 'matrix'" class="section-block">
      <div class="section-title">
        <span>算符优先关系矩阵 P[a, b]</span>
        <span class="meta-hint">
          <template v-if="activeMeta?.leftTerminal && activeMeta?.rightTerminal">
            回放联动：比较 <strong class="mono">{{ activeMeta.leftTerminal }} {{ activeMeta.relation ?? '?' }} {{ activeMeta.rightTerminal }}</strong>
          </template>
          <template v-else>&lt; 移进 · = 匹配 · &gt; 归约</template>
        </span>
      </div>
      <div class="table-scroll">
        <table class="data-table matrix-table">
          <thead>
            <tr>
              <th>a \ b</th>
              <th
                v-for="col in symbols"
                :key="col"
                :class="{ 'axis-active': activeMeta?.rightTerminal === col }"
              >
                {{ col }}
              </th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="row in symbols" :key="row">
              <td :class="{ 'axis-active': activeMeta?.leftTerminal === row }">
                <strong>{{ row }}</strong>
              </td>
              <td
                v-for="col in symbols"
                :key="col"
                :class="{
                  'cell-conflict': cellRels(row, col).length > 1,
                  'cell-active-link': isActiveCell(row, col),
                  'cell-empty': cellRels(row, col).length === 0,
                  'rel-lt': cellRels(row, col).length === 1 && cellRels(row, col)[0] === '<',
                  'rel-eq': cellRels(row, col).length === 1 && cellRels(row, col)[0] === '=',
                  'rel-gt': cellRels(row, col).length === 1 && cellRels(row, col)[0] === '>',
                }"
                :data-testid="`op-cell-${row}-${col}`"
              >
                {{ cellRels(row, col).length === 0 ? '·' : cellRels(row, col).join(' / ') }}
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>

    <div v-show="activeTab === 'sets'" class="section-block">
      <div class="section-title">
        <span>FIRSTVT 与 LASTVT 集合</span>
        <span class="meta-hint">{{ grammar.nonterminals.length }} 个非终结符</span>
      </div>
      <div class="table-scroll">
        <table class="data-table">
          <thead>
            <tr>
              <th>非终结符</th>
              <th>FIRSTVT</th>
              <th>LASTVT</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="nt in grammar.nonterminals" :key="nt">
              <td><strong>{{ nt }}</strong></td>
              <td>
                <span v-for="sym in sortedSetKeys(result.firstVT[nt])" :key="sym" class="token-chip">
                  {{ sym }}
                </span>
                <span v-if="sortedSetKeys(result.firstVT[nt]).length === 0" class="cell-empty">∅</span>
              </td>
              <td>
                <span v-for="sym in sortedSetKeys(result.lastVT[nt])" :key="sym" class="token-chip">
                  {{ sym }}
                </span>
                <span v-if="sortedSetKeys(result.lastVT[nt]).length === 0" class="cell-empty">∅</span>
              </td>
            </tr>
          </tbody>
        </table>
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

.diag-list {
  margin: 0;
  padding-left: 18px;
  font-size: 12px;
}

.meta-hint {
  font-weight: 400;
  color: var(--text-muted);
}

.matrix-table th,
.matrix-table td {
  text-align: center;
  min-width: 44px;
}

.axis-active {
  background: var(--accent-soft) !important;
  color: var(--accent) !important;
}

.rel-lt {
  color: var(--shift-text);
  font-weight: 600;
}

.rel-eq {
  color: var(--ok-text);
  font-weight: 600;
}

.rel-gt {
  color: var(--reduce-text);
  font-weight: 600;
}
</style>
