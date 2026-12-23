<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import {
  AlertCircle,
  BookOpen,
  Code2,
  FolderOpen,
  Moon,
  Play,
  RefreshCw,
  Sun,
  Trash2,
  Wifi,
  WifiOff,
} from 'lucide-vue-next'
import GrammarEditor from '../components/GrammarEditor.vue'
import HelpModal from '../components/HelpModal.vue'
import LL1ResultView from '../components/LL1ResultView.vue'
import LR0ResultView from '../components/LR0ResultView.vue'
import OperatorResultView from '../components/OperatorResultView.vue'
import TracePanel from '../components/TracePanel.vue'
import TransformResultView from '../components/TransformResultView.vue'
import { useAnalyzer } from '../composables/useAnalyzer'
import { useTheme } from '../composables/useTheme'
import { GRAMMAR_EXAMPLES } from '../examples/grammars'
import type {
  AnalysisMethod,
  LL1Result,
  LR0Result,
  OperatorResult,
  TransformResult,
} from '../types/api'

const METHODS: Array<{ id: AnalysisMethod; label: string }> = [
  { id: 'll1', label: 'LL(1) 预测分析' },
  { id: 'operator', label: '算符优先分析' },
  { id: 'lr0', label: 'LR(0) 分析' },
  { id: 'left-recursion', label: '左递归消除' },
  { id: 'factor', label: '左公因子提取' },
]

const { theme, toggleTheme } = useTheme()
const analyzer = useAnalyzer()

const editorRef = ref<InstanceType<typeof GrammarEditor> | null>(null)
const fileInputRef = ref<HTMLInputElement | null>(null)
const helpOpen = ref(false)

const ll1Result = computed(() =>
  analyzer.responseMethod.value === 'll1'
    ? (analyzer.response.value?.result as LL1Result | undefined)
    : undefined,
)

const operatorResult = computed(() =>
  analyzer.responseMethod.value === 'operator'
    ? (analyzer.response.value?.result as OperatorResult | undefined)
    : undefined,
)

const lr0Result = computed(() =>
  analyzer.responseMethod.value === 'lr0'
    ? (analyzer.response.value?.result as LR0Result | undefined)
    : undefined,
)

const transformResult = computed(() =>
  analyzer.responseMethod.value === 'left-recursion' || analyzer.responseMethod.value === 'factor'
    ? (analyzer.response.value?.result as TransformResult | undefined)
    : undefined,
)

function onExampleChange(event: Event) {
  const target = event.target as HTMLSelectElement
  const found = GRAMMAR_EXAMPLES.find((e) => e.id === target.value)
  if (found) {
    analyzer.applyExample(found, true)
  }
}

function triggerFileImport() {
  fileInputRef.value?.click()
}

async function onFileSelected(event: Event) {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  if (!file) return
  const ok = await analyzer.importGrammarFile(file)
  input.value = ''
  if (ok) {
    await analyzer.runAnalysis()
  }
}

function insertEpsilon() {
  editorRef.value?.insertText('ε')
}

onMounted(async () => {
  await analyzer.refreshHealth()
  if (analyzer.backendStatus.value === 'online') {
    await analyzer.runAnalysis()
  }
})
</script>

<template>
  <div class="workbench-shell">
    <!-- 顶栏 -->
    <header class="topbar">
      <div class="brand">
        <span class="brand-icon"><Code2 :size="16" /></span>
        <span class="brand-name">Compiler Analysis Tool</span>
        <span class="brand-sub">语法分析组合工作台</span>
      </div>

      <nav class="method-tabs" aria-label="语法分析方法切换">
        <button
          v-for="item in METHODS"
          :key="item.id"
          type="button"
          :class="['method-tab', { 'is-active': analyzer.method.value === item.id }]"
          :data-testid="'method-' + item.id"
          @click="analyzer.selectMethod(item.id, true)"
        >
          {{ item.label }}
        </button>
      </nav>

      <div class="topbar-actions">
        <button
          type="button"
          :class="[
            'status-pill',
            analyzer.backendStatus.value === 'online'
              ? 'is-online'
              : analyzer.backendStatus.value === 'offline'
                ? 'is-offline'
                : 'is-checking',
          ]"
          :title="analyzer.backendMessage.value"
          data-testid="backend-status"
          @click="analyzer.refreshHealth"
        >
          <Wifi v-if="analyzer.backendStatus.value === 'online'" :size="13" />
          <WifiOff v-else-if="analyzer.backendStatus.value === 'offline'" :size="13" />
          <RefreshCw v-else :size="13" class="spin" />
          <span>
            {{
              analyzer.backendStatus.value === 'online'
                ? '后端已连接'
                : analyzer.backendStatus.value === 'offline'
                  ? '后端未连接'
                  : '检测中...'
            }}
          </span>
        </button>

        <button
          type="button"
          class="icon-btn"
          :title="theme === 'light' ? '切换深色主题' : '切换浅色主题'"
          data-testid="theme-toggle"
          @click="toggleTheme"
        >
          <Moon v-if="theme === 'light'" :size="15" />
          <Sun v-else :size="15" />
        </button>

        <button
          type="button"
          class="icon-btn"
          title="文法规范与使用帮助"
          data-testid="help-button"
          @click="helpOpen = true"
        >
          <BookOpen :size="15" />
        </button>
      </div>
    </header>

    <!-- 主体双栏工作区 -->
    <main class="workspace-grid">
      <!-- 左侧：文法编辑器、示例、文件导入与输入串 -->
      <aside class="left-pane">
        <div class="pane-toolbar">
          <label class="select-wrap" aria-label="选择内置示例文法">
            <select
              id="example-select"
              name="example"
              class="example-select"
              :value="analyzer.selectedExampleId.value"
              data-testid="example-select"
              @change="onExampleChange"
            >
              <option value="" disabled>选择示例文法...</option>
              <optgroup label="合法示例">
                <option
                  v-for="ex in GRAMMAR_EXAMPLES.filter((x) => x.category === '合法示例')"
                  :key="ex.id"
                  :value="ex.id"
                >
                  {{ ex.label }}
                </option>
              </optgroup>
              <optgroup label="冲突与非法">
                <option
                  v-for="ex in GRAMMAR_EXAMPLES.filter((x) => x.category === '冲突与非法')"
                  :key="ex.id"
                  :value="ex.id"
                >
                  {{ ex.label }}
                </option>
              </optgroup>
              <optgroup label="文法变换">
                <option
                  v-for="ex in GRAMMAR_EXAMPLES.filter((x) => x.category === '文法变换')"
                  :key="ex.id"
                  :value="ex.id"
                >
                  {{ ex.label }}
                </option>
              </optgroup>
            </select>
          </label>

          <input
            id="grammar-file-input"
            ref="fileInputRef"
            name="grammarFile"
            type="file"
            accept=".txt,.cfg,.grammar,.bnf,text/plain"
            class="sr-only"
            data-testid="file-input"
            @change="onFileSelected"
          />
          <button
            type="button"
            class="tool-btn"
            title="从本地导入纯文本 CFG 文法文件"
            data-testid="import-file-btn"
            @click="triggerFileImport"
          >
            <FolderOpen :size="14" />
            <span>导入</span>
          </button>

          <button
            type="button"
            class="tool-btn"
            title="清空编辑器与分析结果"
            data-testid="clear-btn"
            @click="analyzer.clearWorkspace"
          >
            <Trash2 :size="14" />
          </button>
        </div>

        <div class="editor-section">
          <div class="editor-header">
            <span class="field-label">上下文无关文法 (CFG)</span>
            <div class="editor-mini-actions">
              <span class="meta-text">{{ analyzer.grammarLineCount.value }} 行</span>
              <button
                type="button"
                class="mini-btn mono"
                title="在光标处插入空串符号 ε"
                @click="insertEpsilon"
              >
                插入 ε
              </button>
            </div>
          </div>

          <div class="editor-wrap">
            <GrammarEditor
              ref="editorRef"
              v-model="analyzer.grammarText.value"
              @run="analyzer.runAnalysis"
            />
          </div>

          <div v-if="analyzer.fileError.value" class="diagnostic-box is-error" data-testid="file-error">
            {{ analyzer.fileError.value }}
          </div>
        </div>

        <div class="input-section">
          <div class="editor-header">
            <label for="token-input" class="field-label">待分析符号串</label>
            <span class="meta-text">
              {{ analyzer.isTransformMethod.value ? '文法变换模式下忽略输入串' : '多字符终结符用空格分隔' }}
            </span>
          </div>
          <input
            id="token-input"
            v-model="analyzer.inputText.value"
            type="text"
            class="token-input mono"
            :disabled="analyzer.isTransformMethod.value"
            :placeholder="analyzer.isTransformMethod.value ? '当前为文法变换模式' : '例如：id + id * id（留空表示空串）'"
            data-testid="token-input"
            @keydown.enter="analyzer.runAnalysis"
          />

          <div class="run-bar">
            <button
              type="button"
              class="run-btn"
              :disabled="analyzer.loading.value"
              data-testid="run-btn"
              @click="analyzer.runAnalysis"
            >
              <RefreshCw v-if="analyzer.loading.value" :size="14" class="spin" />
              <Play v-else :size="14" />
              <span>
                {{
                  analyzer.loading.value
                    ? '计算中...'
                    : analyzer.isTransformMethod.value
                      ? '执行文法变换'
                      : '运行语法分析'
                }}
              </span>
            </button>

            <span v-if="analyzer.durationMs.value !== null" class="latency-pill mono">
              {{ analyzer.durationMs.value }} ms
            </span>
          </div>
        </div>
      </aside>

      <!-- 右侧：上半区静态分析结果 + 下半区分析轨迹与诊断 -->
      <div class="right-pane">
        <section class="analysis-pane" aria-label="静态分析结果">
          <div class="pane-head">
            <span class="pane-title">
              {{ METHODS.find((m) => m.id === analyzer.method.value)?.label }}结果
            </span>
            <span v-if="analyzer.response.value?.grammar" class="meta-text mono">
              开始符号: {{ analyzer.response.value.grammar.start }} ·
              {{ analyzer.response.value.grammar.nonterminals.length }} 非终结符 ·
              {{ analyzer.response.value.grammar.terminals.length }} 终结符
            </span>
          </div>

          <div class="analysis-body">
            <!-- 请求或文法错误 -->
            <div v-if="analyzer.requestError.value" class="diagnostic-box is-error" data-testid="request-error">
              <div class="err-head">
                <AlertCircle :size="16" />
                <strong>{{ analyzer.isNetworkError.value ? '后端连接失败' : '文法或请求错误' }}</strong>
              </div>
              <p class="err-msg">{{ analyzer.requestError.value }}</p>
              <button
                v-if="analyzer.isNetworkError.value"
                type="button"
                class="retry-btn"
                @click="analyzer.runAnalysis"
              >
                重新连接并分析
              </button>
            </div>

            <!-- 加载中 -->
            <div v-else-if="analyzer.loading.value && !analyzer.response.value" class="empty-state">
              正在调用后端引擎计算集合与分析表...
            </div>

            <!-- 结果视图 -->
            <template v-else-if="analyzer.response.value?.grammar">
              <LL1ResultView
                v-if="ll1Result"
                :grammar="analyzer.response.value.grammar"
                :result="ll1Result"
              />
              <OperatorResultView
                v-else-if="operatorResult"
                :grammar="analyzer.response.value.grammar"
                :result="operatorResult"
              />
              <LR0ResultView
                v-else-if="lr0Result"
                :grammar="analyzer.response.value.grammar"
                :result="lr0Result"
              />
              <TransformResultView
                v-else-if="transformResult && (analyzer.responseMethod.value === 'left-recursion' || analyzer.responseMethod.value === 'factor')"
                :original-grammar="analyzer.response.value.grammar"
                :result="transformResult"
                :mode="analyzer.responseMethod.value"
                @apply-grammar="analyzer.applyTransformedGrammar($event, 'll1')"
              />
            </template>

            <!-- 空状态 -->
            <div v-else class="empty-state">
              在左侧编辑或导入上下文无关文法后，点击「运行语法分析」查看集合、分析表与推导过程。
            </div>
          </div>
        </section>

        <div class="trace-pane-wrap">
          <TracePanel
            :trace="analyzer.response.value?.trace"
            :input-error="analyzer.response.value?.inputError"
            :is-transform="analyzer.isTransformMethod.value"
            :loading="analyzer.loading.value"
          />
        </div>
      </div>
    </main>

    <HelpModal :open="helpOpen" @close="helpOpen = false" />
  </div>
</template>

<style scoped>
.workbench-shell {
  display: flex;
  flex-direction: column;
  height: 100vh;
  width: 100%;
  overflow: hidden;
  background: var(--bg-canvas);
}

.topbar {
  height: 48px;
  padding: 0 16px;
  background: var(--bg-surface);
  border-bottom: 1px solid var(--border-subtle);
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  flex-shrink: 0;
}

.brand {
  display: flex;
  align-items: center;
  gap: 8px;
  white-space: nowrap;
}

.brand-icon {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 26px;
  height: 26px;
  border-radius: var(--radius-md);
  background: var(--accent);
  color: #fff;
}

.brand-name {
  font-weight: 600;
  font-size: 13.5px;
  letter-spacing: -0.01em;
}

.brand-sub {
  font-size: 12px;
  color: var(--text-muted);
  padding-left: 8px;
  border-left: 1px solid var(--border-subtle);
}

.method-tabs {
  display: flex;
  align-items: center;
  gap: 2px;
  padding: 3px;
  background: var(--bg-subtle);
  border: 1px solid var(--border-subtle);
  border-radius: var(--radius-md);
  overflow-x: auto;
}

.method-tab {
  padding: 5px 11px;
  border: none;
  border-radius: var(--radius-sm);
  background: transparent;
  color: var(--text-secondary);
  font-size: 12.5px;
  font-weight: 500;
  cursor: pointer;
  white-space: nowrap;
  transition: background-color 0.12s ease, color 0.12s ease;
}

.method-tab:hover {
  color: var(--text-primary);
  background: var(--bg-hover);
}

.method-tab.is-active {
  background: var(--bg-surface);
  color: var(--accent);
  font-weight: 600;
  box-shadow: 0 1px 2px rgba(15, 23, 42, 0.08);
}

.topbar-actions {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-shrink: 0;
}

.status-pill {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 4px 10px;
  border-radius: 999px;
  border: 1px solid var(--border-subtle);
  background: var(--bg-subtle);
  font-size: 12px;
  cursor: pointer;
  white-space: nowrap;
}

.status-pill.is-online {
  color: var(--ok-text);
  background: var(--ok-bg);
  border-color: var(--ok-border);
}

.status-pill.is-offline {
  color: var(--err-text);
  background: var(--err-bg);
  border-color: var(--err-border);
}

.icon-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 30px;
  height: 30px;
  border-radius: var(--radius-md);
  border: 1px solid var(--border-subtle);
  background: var(--bg-surface);
  color: var(--text-secondary);
  cursor: pointer;
}

.icon-btn:hover {
  background: var(--bg-hover);
  color: var(--text-primary);
}

.workspace-grid {
  flex: 1;
  min-height: 0;
  display: grid;
  grid-template-columns: minmax(350px, 37%) minmax(0, 1fr);
}

.left-pane {
  display: flex;
  flex-direction: column;
  min-height: 0;
  background: var(--bg-surface);
  border-right: 1px solid var(--border-subtle);
}

.pane-toolbar {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 10px 12px;
  background: var(--bg-subtle);
  border-bottom: 1px solid var(--border-subtle);
}

.select-wrap {
  flex: 1;
  min-width: 0;
}

.example-select {
  width: 100%;
  height: 30px;
  padding: 0 8px;
  border-radius: var(--radius-md);
  border: 1px solid var(--border-strong);
  background: var(--bg-surface);
  font-size: 12.5px;
  cursor: pointer;
}

.tool-btn {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  height: 30px;
  padding: 0 9px;
  border-radius: var(--radius-md);
  border: 1px solid var(--border-subtle);
  background: var(--bg-surface);
  color: var(--text-secondary);
  font-size: 12px;
  cursor: pointer;
  white-space: nowrap;
}

.tool-btn:hover {
  background: var(--bg-hover);
  color: var(--text-primary);
}

.editor-section {
  flex: 1;
  min-height: 0;
  padding: 12px;
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.editor-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.field-label {
  font-size: 12px;
  font-weight: 600;
  color: var(--text-secondary);
}

.editor-mini-actions {
  display: flex;
  align-items: center;
  gap: 8px;
}

.meta-text {
  font-size: 11.5px;
  color: var(--text-muted);
}

.mini-btn {
  padding: 1px 7px;
  border-radius: var(--radius-sm);
  border: 1px solid var(--border-subtle);
  background: var(--bg-subtle);
  color: var(--text-secondary);
  font-size: 11.5px;
  cursor: pointer;
}

.mini-btn:hover {
  border-color: var(--accent-border);
  color: var(--accent);
  background: var(--accent-soft);
}

.editor-wrap {
  flex: 1;
  min-height: 0;
}

.input-section {
  padding: 12px;
  border-top: 1px solid var(--border-subtle);
  background: var(--bg-subtle);
  display: flex;
  flex-direction: column;
  gap: 8px;
  flex-shrink: 0;
}

.token-input {
  width: 100%;
  height: 34px;
  padding: 0 10px;
  border-radius: var(--radius-md);
  border: 1px solid var(--border-strong);
  background: var(--bg-surface);
  font-size: 13px;
}

.token-input:focus {
  outline: none;
  border-color: var(--accent);
}

.token-input:disabled {
  background: var(--bg-subtle);
  color: var(--text-muted);
  cursor: not-allowed;
}

.run-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
}

.run-btn {
  flex: 1;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  height: 34px;
  padding: 0 14px;
  border-radius: var(--radius-md);
  border: none;
  background: var(--accent);
  color: #fff;
  font-size: 13px;
  font-weight: 500;
  cursor: pointer;
}

.run-btn:hover:not(:disabled) {
  background: var(--accent-hover);
}

.run-btn:disabled {
  opacity: 0.65;
  cursor: wait;
}

.latency-pill {
  padding: 3px 8px;
  border-radius: var(--radius-sm);
  border: 1px solid var(--border-subtle);
  background: var(--bg-surface);
  color: var(--text-muted);
  font-size: 11.5px;
}

.right-pane {
  display: grid;
  grid-template-rows: minmax(0, 1.35fr) minmax(210px, 0.85fr);
  min-height: 0;
  min-width: 0;
}

.analysis-pane {
  display: flex;
  flex-direction: column;
  min-height: 0;
  min-width: 0;
  background: var(--bg-canvas);
}

.pane-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 9px 16px;
  background: var(--bg-subtle);
  border-bottom: 1px solid var(--border-subtle);
  flex-shrink: 0;
}

.pane-title {
  font-size: 12.5px;
  font-weight: 600;
}

.analysis-body {
  flex: 1;
  min-height: 0;
  overflow: auto;
  padding: 14px 16px;
}

.trace-pane-wrap {
  min-height: 0;
  min-width: 0;
}

.empty-state {
  padding: 28px 16px;
  text-align: center;
  color: var(--text-muted);
  border: 1px dashed var(--border-strong);
  border-radius: var(--radius-md);
  background: var(--bg-surface);
}

.err-head {
  display: flex;
  align-items: center;
  gap: 6px;
}

.err-msg {
  margin: 6px 0 0;
}

.retry-btn {
  margin-top: 10px;
  padding: 5px 12px;
  border-radius: var(--radius-sm);
  border: 1px solid var(--err-border);
  background: var(--bg-surface);
  color: var(--err-text);
  font-size: 12px;
  cursor: pointer;
}

.retry-btn:hover {
  background: var(--err-bg);
}

.sr-only {
  position: absolute;
  width: 1px;
  height: 1px;
  padding: 0;
  margin: -1px;
  overflow: hidden;
  clip: rect(0, 0, 0, 0);
  border: 0;
}

.spin {
  animation: spin 1s linear infinite;
}

@keyframes spin {
  from {
    transform: rotate(0deg);
  }
  to {
    transform: rotate(360deg);
  }
}

@media (max-width: 1080px) {
  .workbench-shell {
    height: auto;
    min-height: 100vh;
    overflow: visible;
  }

  .topbar {
    height: auto;
    flex-wrap: wrap;
    padding: 8px 12px;
  }

  .brand-sub {
    display: none;
  }

  .workspace-grid {
    grid-template-columns: 1fr;
  }

  .left-pane {
    border-right: none;
    border-bottom: 1px solid var(--border-subtle);
  }

  .editor-wrap {
    height: 240px;
  }

  .right-pane {
    grid-template-rows: auto auto;
  }
}
</style>
