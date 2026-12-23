<script setup lang="ts">
import { computed } from 'vue'
import { AlertTriangle, CheckCircle2 } from 'lucide-vue-next'
import {
  formatProduction,
  sortedSetKeys,
  type Grammar,
  type LL1Result,
} from '../types/api'

const props = defineProps<{
  grammar: Grammar
  result: LL1Result
}>()

const tableCols = computed(() => [...props.grammar.terminals, '#'])

function cellIndices(nt: string, col: string): number[] {
  return props.result.table[nt]?.[col] ?? []
}
</script>

<template>
  <div class="result-stack">
    <div :class="['diagnostic-box', result.isLL1 ? 'is-ok' : 'is-warn']">
      <div class="diag-header">
        <CheckCircle2 v-if="result.isLL1" :size="15" />
        <AlertTriangle v-else :size="15" />
        <strong>
          {{ result.isLL1 ? '当前文法满足 LL(1) 条件' : '当前文法不是 LL(1) 文法' }}
        </strong>
      </div>
      <ul v-if="result.conflicts.length > 0" class="conflict-list mono">
        <li v-for="(c, idx) in result.conflicts" :key="idx">{{ c }}</li>
      </ul>
    </div>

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
            <tr v-for="nt in grammar.nonterminals" :key="nt">
              <td><strong>{{ nt }}</strong></td>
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
            <tr v-for="(prod, idx) in grammar.productions" :key="idx">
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

    <div class="section-block">
      <div class="section-title">
        <span>LL(1) 预测分析表 M[A, a]</span>
        <span class="meta-hint">单元格冲突以琥珀色高亮并完整保留</span>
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
              <td><strong>{{ nt }}</strong></td>
              <td
                v-for="col in tableCols"
                :key="col"
                :class="{
                  'cell-conflict': cellIndices(nt, col).length > 1,
                  'cell-empty': cellIndices(nt, col).length === 0,
                }"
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
}

.cell-lines {
  display: flex;
  flex-direction: column;
  gap: 2px;
}
</style>
