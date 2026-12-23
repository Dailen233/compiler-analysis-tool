<script setup lang="ts">
import { computed } from 'vue'
import { AlertTriangle, ArrowRight, CheckCircle2 } from 'lucide-vue-next'
import { formatGrammarText, type Grammar, type TransformResult } from '../types/api'

const props = defineProps<{
  originalGrammar: Grammar
  result: TransformResult
  mode: 'left-recursion' | 'factor'
  disabled?: boolean
}>()

const emit = defineEmits<{
  applyGrammar: [grammarText: string]
}>()

const originalText = computed(() => formatGrammarText(props.originalGrammar))
const transformedText = computed(() => formatGrammarText(props.result.grammar))

const addedNonterminals = computed(() => {
  const orig = new Set(props.originalGrammar.nonterminals)
  return props.result.grammar.nonterminals.filter((nt) => !orig.has(nt))
})
</script>

<template>
  <div class="result-stack">
    <div :class="['diagnostic-box', result.error ? 'is-warn' : 'is-ok']">
      <div class="diag-header">
        <AlertTriangle v-if="result.error" :size="15" />
        <CheckCircle2 v-else :size="15" />
        <strong>
          {{
            result.error
              ? result.error
              : mode === 'left-recursion'
                ? result.leftRecursive.length === 0
                  ? '未检测到左递归，文法保持不变'
                  : `已消除左递归（涉及非终结符：${result.leftRecursive.join(', ')}）`
                : result.steps.length === 0
                  ? '未检测到公共左前缀，文法保持不变'
                  : `已完成左公因子提取（共 ${result.steps.length} 步）`
          }}
        </strong>
      </div>
      <div v-if="addedNonterminals.length > 0" class="added-meta">
        引入新非终结符：
        <span v-for="nt in addedNonterminals" :key="nt" class="token-chip">{{ nt }}</span>
      </div>
    </div>

    <div class="compare-grid">
      <div class="code-card">
        <div class="code-card-head">
          <span>原始文法</span>
          <span class="meta-hint tabular">
            {{ originalGrammar.nonterminals.length }} NT · {{ originalGrammar.productions.length }} 条产生式
          </span>
        </div>
        <pre class="code-body mono">{{ originalText }}</pre>
      </div>

      <div class="code-card is-transformed">
        <div class="code-card-head">
          <span>改写后文法</span>
          <button
            v-if="!result.error"
            type="button"
            class="apply-btn"
            :disabled="disabled"
            :title="disabled ? '当前结果已过期，请先重新执行变换后再应用' : '将改写后的文法载入编辑器并运行 LL(1) 分析'"
            data-testid="apply-transformed-btn"
            @click="emit('applyGrammar', transformedText)"
          >
            <span>载入并执行 LL(1)</span>
            <ArrowRight :size="13" />
          </button>
        </div>
        <pre class="code-body mono">{{ transformedText }}</pre>
      </div>
    </div>

    <div class="section-block">
      <div class="section-title">
        <span>分步改写日志</span>
        <span class="meta-hint tabular">{{ result.steps.length }} 步</span>
      </div>
      <div class="steps-card">
        <ol v-if="result.steps.length > 0" class="step-list mono">
          <li v-for="(s, idx) in result.steps" :key="idx">{{ s }}</li>
        </ol>
        <div v-else class="empty-note">无改写步骤。</div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.result-stack {
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.diag-header {
  display: flex;
  align-items: center;
  gap: 6px;
}

.added-meta {
  margin-top: 6px;
  font-size: 12px;
}

.compare-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(260px, 1fr));
  gap: 12px;
}

.code-card {
  border: 1px solid var(--border-subtle);
  border-radius: var(--radius-md);
  background: var(--bg-surface);
  overflow: hidden;
}

.code-card.is-transformed {
  border-color: var(--accent-border);
}

.code-card-head {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 8px;
  padding: 7px 11px;
  background: var(--bg-subtle);
  border-bottom: 1px solid var(--border-subtle);
  font-size: 12px;
  font-weight: 600;
}

.code-body {
  margin: 0;
  padding: 12px;
  font-size: 12.5px;
  line-height: 1.65;
  overflow-x: auto;
  background: var(--bg-code);
}

.apply-btn {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  padding: 3px 9px;
  border-radius: var(--radius-sm);
  border: 1px solid var(--accent-border);
  background: var(--accent-soft);
  color: var(--accent);
  font-size: 12px;
  font-weight: 500;
  cursor: pointer;
}

.apply-btn:hover:not(:disabled) {
  background: var(--accent);
  color: #fff;
}

.apply-btn:disabled {
  opacity: 0.45;
  cursor: not-allowed;
}

.steps-card {
  border: 1px solid var(--border-subtle);
  border-radius: var(--radius-md);
  background: var(--bg-surface);
  padding: 10px 14px;
}

.step-list {
  margin: 0;
  padding-left: 20px;
  font-size: 12px;
  line-height: 1.65;
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.meta-hint,
.empty-note {
  color: var(--text-muted);
  font-weight: 400;
  font-size: 12px;
}
</style>
