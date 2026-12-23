<script setup lang="ts">
import { computed } from 'vue'
import { AlertTriangle, CheckCircle2, XCircle } from 'lucide-vue-next'
import { sortedSetKeys, type Grammar, type OperatorResult } from '../types/api'

const props = defineProps<{
  grammar: Grammar
  result: OperatorResult
}>()

const symbols = computed(() => [...props.grammar.terminals, '#'])

function cellRels(row: string, col: string): string[] {
  return props.result.table[row]?.[col] ?? []
}
</script>

<template>
  <div class="result-stack">
    <div
      :class="[
        'diagnostic-box',
        result.valid ? 'is-ok' : result.errors.length > 0 ? 'is-error' : 'is-warn',
      ]"
    >
      <div class="diag-header">
        <CheckCircle2 v-if="result.valid" :size="15" />
        <XCircle v-else-if="result.errors.length > 0" :size="15" />
        <AlertTriangle v-else :size="15" />
        <strong>
          {{
            result.valid
              ? '当前文法满足算符优先文法条件'
              : result.errors.length > 0
                ? '文法不符合算符文法结构要求'
                : '算符优先关系表存在冲突'
          }}
        </strong>
      </div>
      <ul v-if="result.errors.length > 0" class="diag-list mono">
        <li v-for="(err, idx) in result.errors" :key="idx">{{ err }}</li>
      </ul>
      <ul v-if="result.conflicts.length > 0" class="diag-list mono">
        <li v-for="(c, idx) in result.conflicts" :key="idx">{{ c }}</li>
      </ul>
    </div>

    <div class="section-block">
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

    <div class="section-block">
      <div class="section-title">
        <span>算符优先关系表</span>
        <span class="meta-hint">&lt; 移进 · = 匹配 · &gt; 归约</span>
      </div>
      <div class="table-scroll">
        <table class="data-table matrix-table">
          <thead>
            <tr>
              <th>a \ b</th>
              <th v-for="col in symbols" :key="col">{{ col }}</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="row in symbols" :key="row">
              <td><strong>{{ row }}</strong></td>
              <td
                v-for="col in symbols"
                :key="col"
                :class="{
                  'cell-conflict': cellRels(row, col).length > 1,
                  'cell-empty': cellRels(row, col).length === 0,
                  'rel-lt': cellRels(row, col).length === 1 && cellRels(row, col)[0] === '<',
                  'rel-eq': cellRels(row, col).length === 1 && cellRels(row, col)[0] === '=',
                  'rel-gt': cellRels(row, col).length === 1 && cellRels(row, col)[0] === '>',
                }"
              >
                {{ cellRels(row, col).length === 0 ? '·' : cellRels(row, col).join(' / ') }}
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

.diag-list {
  margin: 6px 0 0;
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
