<script setup lang="ts">
import { computed, onMounted, onUnmounted, shallowRef, useTemplateRef, watch } from 'vue'
import {
  AlertCircle,
  AlertTriangle,
  BookOpen,
  Check,
  Code2,
  Copy,
  Download,
  FolderOpen,
  Minimize2,
  Moon,
  PanelLeftClose,
  PanelLeftOpen,
  Play,
  Presentation,
  RefreshCw,
  Sun,
  Trash2,
  Wifi,
  WifiOff,
} from '@lucide/vue'
import GrammarEditor from '../components/GrammarEditor.vue'
import HelpModal from '../components/HelpModal.vue'
import LL1ResultView from '../components/LL1ResultView.vue'
import LR0ResultView from '../components/LR0ResultView.vue'
import OperatorResultView from '../components/OperatorResultView.vue'
import TracePanel from '../components/TracePanel.vue'
import TransformResultView from '../components/TransformResultView.vue'
import { useAnalyzer } from '../composables/useAnalyzer'
import { usePlayback } from '../composables/usePlayback'
import { useTheme } from '../composables/useTheme'
import { GRAMMAR_EXAMPLES } from '../examples/grammars'
import type {
  AnalysisMethod,
  LL1Result,
  LR0Result,
  OperatorResult,
  TransformResult,
} from '../types/api'
import { buildJsonExport, buildMarkdownReport } from '../utils/exportResult'

const METHODS: ReadonlyArray<{ id: AnalysisMethod; label: string }> = [
  { id: 'll1', label: 'LL(1)' },
  { id: 'operator', label: '算符优先' },
  { id: 'lr0', label: 'LR(0)' },
  { id: 'left-recursion', label: '左递归消除' },
  { id: 'factor', label: '左公因子提取' },
]

const LEFT_WIDTH_MIN = 290
const LEFT_WIDTH_MAX = 560
const TRACE_HEIGHT_MIN = 160
const TRACE_HEIGHT_MAX = 560
const LAYOUT_STORAGE_KEY = 'compiler-workbench-layout-v1'

function loadSavedLayout(): { leftWidth?: number; traceHeight?: number; customTrace?: boolean } {
  try {
    const raw = window.localStorage.getItem(LAYOUT_STORAGE_KEY)
    if (!raw) return {}
    const parsed = JSON.parse(raw) as { leftWidth?: number; traceHeight?: number; customTrace?: boolean }
    return parsed && typeof parsed === 'object' ? parsed : {}
  } catch {
    return {}
  }
}

function saveLayout(data: { leftWidth: number; traceHeight: number; customTrace: boolean }) {
  try {
    window.localStorage.setItem(LAYOUT_STORAGE_KEY, JSON.stringify(data))
  } catch {
    // ignore storage quota/privacy restrictions
  }
}

const { theme, toggleTheme } = useTheme()
const analyzer = useAnalyzer()

const editorRef = useTemplateRef<InstanceType<typeof GrammarEditor>>('editor')
const fileInputRef = useTemplateRef<HTMLInputElement>('fileInput')
const helpOpen = shallowRef(false)
const presentationMode = shallowRef(false)
const copiedMark = shallowRef(false)
const copyFeedback = shallowRef<{ ok: boolean; text: string } | null>(null)
const locatedNonterminal = shallowRef<string>('')

// 可调整、可折叠面板布局状态（持久化用户拖动偏好，并在未手动调整时按算法自适应分配空间）
const savedLayout = loadSavedLayout()
const leftWidth = shallowRef(
  typeof savedLayout.leftWidth === 'number'
    ? Math.min(LEFT_WIDTH_MAX, Math.max(LEFT_WIDTH_MIN, savedLayout.leftWidth))
    : 368,
)
const leftCollapsed = shallowRef(false)
const initialTraceHeight = typeof window !== 'undefined' && window.innerHeight >= 960 ? 320 : 250
const traceHeight = shallowRef(
  typeof savedLayout.traceHeight === 'number'
    ? Math.min(TRACE_HEIGHT_MAX, Math.max(TRACE_HEIGHT_MIN, savedLayout.traceHeight))
    : initialTraceHeight,
)
const hasCustomTraceHeight = shallowRef(Boolean(savedLayout.customTrace))
const traceCollapsed = shallowRef(false)
const resizingAxis = shallowRef<'left' | 'trace' | null>(null)

let dragStartPos = 0
let dragStartSize = 0

// 统一基于不可变且算法匹配的快照派生所有结果视图与回放状态
const activeTrace = computed(() => analyzer.matchedSnapshot.value?.response.trace)
const playbackDisabled = computed(() => !analyzer.canInteractWithSnapshot.value)

const playback = usePlayback({
  trace: activeTrace,
  disabled: playbackDisabled,
})

const currentActiveMeta = computed(() => {
  if (!analyzer.canInteractWithSnapshot.value) return null
  return playback.currentStep.value?.meta ?? null
})

const highlightEditorNT = computed(() => {
  if (locatedNonterminal.value) return locatedNonterminal.value
  const meta = currentActiveMeta.value
  if (meta?.nonterminal) return meta.nonterminal
  return undefined
})

const ll1Result = computed(() =>
  analyzer.matchedSnapshot.value?.method === 'll1'
    ? (analyzer.matchedSnapshot.value.response.result as LL1Result | undefined)
    : undefined,
)

const operatorResult = computed(() =>
  analyzer.matchedSnapshot.value?.method === 'operator'
    ? (analyzer.matchedSnapshot.value.response.result as OperatorResult | undefined)
    : undefined,
)

const lr0Result = computed(() =>
  analyzer.matchedSnapshot.value?.method === 'lr0'
    ? (analyzer.matchedSnapshot.value.response.result as LR0Result | undefined)
    : undefined,
)

const transformResult = computed(() => {
  const m = analyzer.matchedSnapshot.value?.method
  if (m === 'left-recursion' || m === 'factor') {
    return analyzer.matchedSnapshot.value?.response.result as TransformResult | undefined
  }
  return undefined
})

const showTracePane = computed(() => !analyzer.isTransformMethod.value)

/**
 * 自适应空间分配（B6 4.1）：
 * LL(1) / 算符优先表通常紧凑，若用户未手动固定轨迹高度且存在正常结果，
 * 上半区按内容自适应高度（上限 54%），将富余空间交给分析轨迹与栈演示。
 */
const useAdaptiveCompactTop = computed(
  () =>
    showTracePane.value &&
    !traceCollapsed.value &&
    !hasCustomTraceHeight.value &&
    !analyzer.visibleErrorState.value &&
    (analyzer.method.value === 'll1' || analyzer.method.value === 'operator') &&
    Boolean(analyzer.matchedSnapshot.value?.response.grammar),
)

const validExamples = GRAMMAR_EXAMPLES.filter((x) => x.category === '合法示例')
const conflictExamples = GRAMMAR_EXAMPLES.filter((x) => x.category === '冲突与非法')
const transformExamples = GRAMMAR_EXAMPLES.filter((x) => x.category === '文法变换')

function onExampleChange(event: Event) {
  const target = event.target as HTMLSelectElement
  const found = GRAMMAR_EXAMPLES.find((e) => e.id === target.value)
  if (found) {
    locatedNonterminal.value = ''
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
    locatedNonterminal.value = ''
    await analyzer.runAnalysis()
  }
}

function insertEpsilon() {
  editorRef.value?.insertText('ε')
}

function handleLocateNonterminal(nt: string) {
  locatedNonterminal.value = nt
  if (leftCollapsed.value) {
    leftCollapsed.value = false
  }
}

let copyTimer: ReturnType<typeof setTimeout> | null = null

function showCopyFeedback(ok: boolean, text: string) {
  copyFeedback.value = { ok, text }
  if (copyTimer) clearTimeout(copyTimer)
  copyTimer = setTimeout(() => {
    copyFeedback.value = null
    copiedMark.value = false
  }, 3000)
}

async function copyMarkdownResult() {
  const snap = analyzer.matchedSnapshot.value
  if (!snap || analyzer.isResultStale.value) return
  if (typeof navigator === 'undefined' || !navigator.clipboard?.writeText) {
    showCopyFeedback(false, '复制失败：当前环境不支持剪贴板 API，请使用导出 JSON')
    return
  }
  try {
    await navigator.clipboard.writeText(buildMarkdownReport(snap))
    copiedMark.value = true
    showCopyFeedback(true, '已复制 Markdown 报告到剪贴板')
  } catch {
    copiedMark.value = false
    showCopyFeedback(false, '复制失败：浏览器拒绝剪贴板访问，请使用导出 JSON')
  }
}

async function togglePresentationMode() {
  const next = !presentationMode.value
  presentationMode.value = next
  document.documentElement.setAttribute('data-presentation', next ? 'true' : 'false')
  try {
    if (next && document.documentElement.requestFullscreen && !document.fullscreenElement) {
      await document.documentElement.requestFullscreen()
    } else if (!next && document.fullscreenElement && document.exitFullscreen) {
      await document.exitFullscreen()
    }
  } catch {
    // 浏览器策略或无头环境拒绝全屏时，仍保留演示模式放大排版
  }
}

function onFullscreenChange() {
  if (!document.fullscreenElement && presentationMode.value) {
    // 若用户按 Esc 退出原生全屏，保留手动开关可控，不强制干扰非全屏演示
  }
}

function downloadJsonResult() {
  const snap = analyzer.matchedSnapshot.value
  if (!snap || analyzer.isResultStale.value) return
  const blob = new Blob([buildJsonExport(snap)], { type: 'application/json;charset=utf-8' })
  const url = URL.createObjectURL(blob)
  const link = document.createElement('a')
  link.href = url
  link.download = `compiler-analysis-${snap.method}.json`
  document.body.appendChild(link)
  link.click()
  document.body.removeChild(link)
  URL.revokeObjectURL(url)
}

// 面板拖动调整大小
function startResizeLeft(event: PointerEvent) {
  resizingAxis.value = 'left'
  dragStartPos = event.clientX
  dragStartSize = leftWidth.value
  window.addEventListener('pointermove', onResizeMove)
  window.addEventListener('pointerup', stopResize)
}

function startResizeTrace(event: PointerEvent) {
  resizingAxis.value = 'trace'
  dragStartPos = event.clientY
  dragStartSize = traceHeight.value
  window.addEventListener('pointermove', onResizeMove)
  window.addEventListener('pointerup', stopResize)
}

function onResizeMove(event: PointerEvent) {
  if (resizingAxis.value === 'left') {
    const next = dragStartSize + (event.clientX - dragStartPos)
    leftWidth.value = Math.min(LEFT_WIDTH_MAX, Math.max(LEFT_WIDTH_MIN, Math.round(next)))
  } else if (resizingAxis.value === 'trace') {
    const next = dragStartSize - (event.clientY - dragStartPos)
    traceHeight.value = Math.min(TRACE_HEIGHT_MAX, Math.max(TRACE_HEIGHT_MIN, Math.round(next)))
    hasCustomTraceHeight.value = true
  }
}

function stopResize() {
  if (resizingAxis.value !== null) {
    saveLayout({
      leftWidth: leftWidth.value,
      traceHeight: traceHeight.value,
      customTrace: hasCustomTraceHeight.value,
    })
  }
  resizingAxis.value = null
  window.removeEventListener('pointermove', onResizeMove)
  window.removeEventListener('pointerup', stopResize)
}

// 全局回放快捷键：严格不劫持按钮、链接、原生表单控件、CodeMirror 与已打开的弹窗
function onGlobalKeydown(event: KeyboardEvent) {
  if (event.key === 'Escape') {
    if (helpOpen.value) {
      helpOpen.value = false
      return
    }
    if (presentationMode.value) {
      void togglePresentationMode()
      return
    }
  }

  if (helpOpen.value) return

  if ((event.ctrlKey || event.metaKey) && event.key === 'Enter') {
    event.preventDefault()
    void analyzer.runAnalysis()
    return
  }

  const target = event.target as HTMLElement | null
  const interactiveTags = new Set(['INPUT', 'TEXTAREA', 'SELECT', 'BUTTON', 'A'])
  const isInteractiveTarget =
    (target !== null && interactiveTags.has(target.tagName)) ||
    Boolean(target?.isContentEditable) ||
    Boolean(target?.closest('.cm-editor, [role="dialog"], [role="button"], [role="tab"], [role="slider"]'))

  if (isInteractiveTarget || playbackDisabled.value || !playback.hasSteps.value || !showTracePane.value) {
    return
  }
  if (event.key === 'ArrowRight') {
    event.preventDefault()
    playback.next()
  } else if (event.key === 'ArrowLeft') {
    event.preventDefault()
    playback.prev()
  } else if (event.key === ' ') {
    event.preventDefault()
    playback.togglePlay()
  }
}

watch(
  () => analyzer.grammarText.value,
  () => {
    locatedNonterminal.value = ''
  },
)

onMounted(async () => {
  window.addEventListener('keydown', onGlobalKeydown)
  document.addEventListener('fullscreenchange', onFullscreenChange)
  await analyzer.refreshHealth()
  if (analyzer.backendStatus.value === 'online') {
    await analyzer.runAnalysis()
  }
})

onUnmounted(() => {
  stopResize()
  if (copyTimer) clearTimeout(copyTimer)
  document.documentElement.removeAttribute('data-presentation')
  window.removeEventListener('keydown', onGlobalKeydown)
  document.removeEventListener('fullscreenchange', onFullscreenChange)
})
</script>

<template>
  <div class="workbench-shell" :class="{ 'is-resizing': resizingAxis !== null }">
    <!-- 顶栏：极简品牌 + 算法导航 + 导出/状态/主题/帮助 -->
    <header class="topbar">
      <div class="brand">
        <span class="brand-icon"><Code2 :size="15" /></span>
        <span class="brand-name">Compiler Analysis Tool</span>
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
          class="icon-btn"
          :disabled="!analyzer.canInteractWithSnapshot.value"
          :title="copiedMark ? '已复制 Markdown 报告' : '复制分析报告 (Markdown)'"
          data-testid="export-copy-btn"
          @click="copyMarkdownResult"
        >
          <Check v-if="copiedMark" :size="14" />
          <Copy v-else :size="14" />
        </button>

        <button
          type="button"
          class="icon-btn"
          :disabled="!analyzer.canInteractWithSnapshot.value"
          title="导出结构化结果 (JSON)"
          data-testid="export-json-btn"
          @click="downloadJsonResult"
        >
          <Download :size="14" />
        </button>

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
          <Wifi v-if="analyzer.backendStatus.value === 'online'" :size="12" />
          <WifiOff v-else-if="analyzer.backendStatus.value === 'offline'" :size="12" />
          <RefreshCw v-else :size="12" class="spin" />
          <span>
            {{
              analyzer.backendStatus.value === 'online'
                ? '后端在线'
                : analyzer.backendStatus.value === 'offline'
                  ? '后端离线'
                  : '检测中'
            }}
          </span>
        </button>

        <button
          type="button"
          :class="['present-btn', { 'is-active': presentationMode }]"
          :title="presentationMode ? '退出演示模式 (Esc)' : '切换课堂演示模式（大字号投影优化）'"
          data-testid="presentation-toggle"
          @click="togglePresentationMode"
        >
          <Minimize2 v-if="presentationMode" :size="13" />
          <Presentation v-else :size="13" />
          <span>{{ presentationMode ? '退出演示' : '演示模式' }}</span>
        </button>

        <button
          type="button"
          class="icon-btn"
          :title="theme === 'light' ? '切换深色主题' : '切换浅色主题'"
          data-testid="theme-toggle"
          @click="toggleTheme"
        >
          <Moon v-if="theme === 'light'" :size="14" />
          <Sun v-else :size="14" />
        </button>

        <button
          type="button"
          class="icon-btn"
          title="文法规范与快捷键帮助"
          data-testid="help-button"
          @click="helpOpen = true"
        >
          <BookOpen :size="14" />
        </button>
      </div>
    </header>

    <!-- 主工作区：可调宽/折叠左侧栏 + 右侧主结果与轨迹区 -->
    <main class="workspace-body">
      <!-- 折叠态极窄竖栏 -->
      <div v-if="leftCollapsed" class="collapsed-rail" data-testid="left-collapsed-rail">
        <button
          type="button"
          class="icon-btn"
          title="展开文法编辑区"
          data-testid="left-expand-btn"
          @click="leftCollapsed = false"
        >
          <PanelLeftOpen :size="15" />
        </button>
        <span class="rail-label">文法编辑</span>
      </div>

      <!-- 展开态左侧编辑区 -->
      <aside
        v-else
        class="left-pane"
        :style="{ width: leftWidth + 'px' }"
        data-testid="left-pane"
      >
        <div class="pane-toolbar">
          <select
            id="example-select"
            name="example"
            class="example-select"
            aria-label="选择内置示例文法"
            :value="analyzer.selectedExampleId.value"
            data-testid="example-select"
            @change="onExampleChange"
          >
            <option value="" disabled>选择示例文法...</option>
            <optgroup label="合法示例">
              <option v-for="ex in validExamples" :key="ex.id" :value="ex.id">
                {{ ex.label }}
              </option>
            </optgroup>
            <optgroup label="冲突与非法">
              <option v-for="ex in conflictExamples" :key="ex.id" :value="ex.id">
                {{ ex.label }}
              </option>
            </optgroup>
            <optgroup label="文法变换">
              <option v-for="ex in transformExamples" :key="ex.id" :value="ex.id">
                {{ ex.label }}
              </option>
            </optgroup>
          </select>

          <input
            id="grammar-file-input"
            ref="fileInput"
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
            title="导入纯文本 CFG 文件"
            data-testid="import-file-btn"
            @click="triggerFileImport"
          >
            <FolderOpen :size="13" />
            <span>导入</span>
          </button>

          <button
            type="button"
            class="tool-btn icon-only"
            title="清空工作区"
            data-testid="clear-btn"
            @click="analyzer.clearWorkspace"
          >
            <Trash2 :size="13" />
          </button>

          <button
            type="button"
            class="tool-btn icon-only"
            title="折叠左侧面板"
            data-testid="left-collapse-btn"
            @click="leftCollapsed = true"
          >
            <PanelLeftClose :size="13" />
          </button>
        </div>

        <div class="editor-section">
          <div class="editor-header">
            <div class="editor-title-group">
              <span class="field-label">文法产生式</span>
              <span v-if="analyzer.importedFileName.value" class="file-chip mono" data-testid="imported-filename">
                {{ analyzer.importedFileName.value }}
              </span>
            </div>
            <div class="editor-mini-actions">
              <span class="meta-text tabular">{{ analyzer.grammarLineCount.value }} 行</span>
              <button type="button" class="mini-btn mono" title="在光标处插入 ε" @click="insertEpsilon">
                + ε
              </button>
            </div>
          </div>

          <div class="editor-wrap">
            <GrammarEditor
              ref="editor"
              v-model="analyzer.grammarText.value"
              :error-line="analyzer.activeErrorLine.value"
              :highlight-nonterminal="highlightEditorNT"
              @run="analyzer.runAnalysis"
            />
          </div>

          <!-- 文法行级诊断提示条（避免重复拼接行号前缀） -->
          <div
            v-if="analyzer.activeErrorLine.value"
            class="line-diag-bar"
            data-testid="editor-line-diagnostic"
          >
            <AlertCircle :size="13" />
            <span>
              {{
                analyzer.activeErrorLineMessage.value.startsWith('第 ')
                  ? analyzer.activeErrorLineMessage.value
                  : `第 ${analyzer.activeErrorLine.value} 行：${analyzer.activeErrorLineMessage.value}`
              }}
            </span>
          </div>

          <div v-if="analyzer.fileError.value" class="diagnostic-box is-error" data-testid="file-error">
            {{ analyzer.fileError.value }}
          </div>
        </div>

        <!-- 紧凑文法符号索引（仅当与当前编辑器文法一致时显示，避免编辑后残留旧符号） -->
        <div
          v-if="analyzer.consistentGrammar.value"
          class="symbol-index"
          data-testid="grammar-symbol-index"
        >
          <div class="symbol-index-row">
            <span class="symbol-index-label">非终结符</span>
            <div class="symbol-chips">
              <button
                v-for="nt in analyzer.consistentGrammar.value.nonterminals"
                :key="nt"
                type="button"
                class="sym-chip is-nt mono"
                :class="{ 'is-start': nt === analyzer.consistentGrammar.value.start }"
                :title="nt === analyzer.consistentGrammar.value.start ? '开始符号（点击定位）' : '点击在编辑器定位产生式'"
                @click="handleLocateNonterminal(nt)"
              >
                {{ nt }}
              </button>
            </div>
          </div>
          <div class="symbol-index-row">
            <span class="symbol-index-label">终结符</span>
            <div class="symbol-chips">
              <span
                v-for="t in analyzer.consistentGrammar.value.terminals"
                :key="t"
                class="sym-chip mono"
              >
                {{ t }}
              </span>
              <span
                v-if="analyzer.consistentGrammar.value.terminals.length === 0"
                class="meta-text"
              >
                无终结符
              </span>
            </div>
          </div>
        </div>

        <div class="input-section">
          <div class="editor-header">
            <label for="token-input" class="field-label">待分析符号串</label>
            <span class="meta-text">
              {{ analyzer.isTransformMethod.value ? '变换模式忽略输入' : '多字符终结符以空格分隔' }}
            </span>
          </div>
          <input
            id="token-input"
            v-model="analyzer.inputText.value"
            type="text"
            class="token-input mono"
            :disabled="analyzer.isTransformMethod.value"
            :placeholder="analyzer.isTransformMethod.value ? '文法变换模式无需待分析串' : '例如：id + id * id（留空为空串）'"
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
              <Play v-else :size="13" />
              <span>
                {{
                  analyzer.loading.value
                    ? '正在分析...'
                    : analyzer.isTransformMethod.value
                      ? '执行文法变换'
                      : '运行语法分析'
                }}
              </span>
            </button>
          </div>
        </div>
      </aside>

      <!-- 水平拖动分隔条 -->
      <div
        v-if="!leftCollapsed"
        class="resize-handle-v"
        role="separator"
        aria-orientation="vertical"
        aria-label="拖动调整左侧面板宽度"
        data-testid="resize-left-handle"
        @pointerdown="startResizeLeft"
      />

      <!-- 右侧主工作区 -->
      <div class="right-pane">
        <!-- 一致性/过期提示横条（B5-1 核心护栏） -->
        <div
          v-if="analyzer.isResultStale.value && !analyzer.loading.value"
          class="stale-banner"
          data-testid="stale-banner"
        >
          <div class="stale-left">
            <AlertTriangle :size="14" />
            <span>{{ analyzer.staleReason.value }}</span>
          </div>
          <button type="button" class="stale-action" data-testid="stale-rerun-btn" @click="analyzer.runAnalysis">
            立即重新分析
          </button>
        </div>

        <!-- 上半区：分析结果主区（短表自适应高度，将富余空间释放给轨迹演示） -->
        <section
          class="analysis-pane"
          :class="{
            'is-stale-surface': analyzer.isResultStale.value && analyzer.matchedSnapshot.value,
            'is-compact-adaptive': useAdaptiveCompactTop,
          }"
          aria-label="核心分析结果"
        >
          <div class="analysis-body">
            <!-- 结构化错误诊断卡片（仅展示仍与当前交互一致的可见错误） -->
            <div
              v-if="analyzer.visibleErrorState.value"
              class="diagnostic-box is-error error-card"
              :data-error-category="analyzer.visibleErrorState.value.category"
              data-testid="request-error"
            >
              <div class="err-head">
                <AlertCircle :size="16" />
                <strong>{{ analyzer.visibleErrorState.value.title }}</strong>
                <span v-if="analyzer.visibleErrorState.value.status > 0" class="err-code mono">
                  HTTP {{ analyzer.visibleErrorState.value.status }}
                </span>
              </div>
              <p class="err-msg">{{ analyzer.visibleErrorState.value.message }}</p>
              <p class="err-hint">{{ analyzer.visibleErrorState.value.recoveryHint }}</p>
              <div class="err-actions">
                <button
                  v-if="
                    analyzer.visibleErrorState.value.category === 'backend_offline' ||
                    analyzer.visibleErrorState.value.category === 'network_error' ||
                    analyzer.visibleErrorState.value.category === 'server_error'
                  "
                  type="button"
                  class="retry-btn"
                  data-testid="retry-btn"
                  @click="analyzer.runAnalysis"
                >
                  重新连接并分析
                </button>
                <button
                  v-if="analyzer.visibleErrorState.value.category === 'invalid_grammar'"
                  type="button"
                  class="retry-btn"
                  @click="helpOpen = true"
                >
                  查看文法书写规范
                </button>
              </div>
            </div>

            <div v-else-if="analyzer.loading.value && !analyzer.matchedSnapshot.value" class="empty-state">
              正在调用后端分析引擎计算集合与分析表...
            </div>

            <template v-else-if="analyzer.matchedSnapshot.value?.response.grammar">
              <LL1ResultView
                v-if="ll1Result"
                :grammar="analyzer.matchedSnapshot.value.response.grammar"
                :result="ll1Result"
                :active-meta="currentActiveMeta"
                @locate-nonterminal="handleLocateNonterminal"
              />
              <OperatorResultView
                v-else-if="operatorResult"
                :grammar="analyzer.matchedSnapshot.value.response.grammar"
                :result="operatorResult"
                :active-meta="currentActiveMeta"
              />
              <LR0ResultView
                v-else-if="lr0Result"
                :grammar="analyzer.matchedSnapshot.value.response.grammar"
                :result="lr0Result"
                :active-meta="currentActiveMeta"
              />
              <TransformResultView
                v-else-if="
                  transformResult &&
                  (analyzer.matchedSnapshot.value.method === 'left-recursion' ||
                    analyzer.matchedSnapshot.value.method === 'factor')
                "
                :original-grammar="analyzer.matchedSnapshot.value.response.grammar"
                :result="transformResult"
                :mode="analyzer.matchedSnapshot.value.method"
                :disabled="!analyzer.canInteractWithSnapshot.value"
                @apply-grammar="analyzer.applyTransformedGrammar($event, 'll1')"
              />
            </template>

            <div v-else class="empty-state">
              <template v-if="analyzer.isMethodMismatch.value">
                已切换至「{{ METHODS.find((m) => m.id === analyzer.method.value)?.label }}」，点击「运行语法分析」生成当前算法的最新结果。
              </template>
              <template v-else>
                在左侧编辑或导入上下文无关文法后，点击「运行语法分析」查看集合、分析表、自动机与推导回放。
              </template>
            </div>
          </div>
        </section>

        <!-- 纵向拖动分隔条 + 下半区轨迹回放（变换模式下自动收起，避免空占空间） -->
        <template v-if="showTracePane">
          <div
            v-if="!traceCollapsed"
            class="resize-handle-h"
            role="separator"
            aria-orientation="horizontal"
            aria-label="拖动调整分析过程高度"
            data-testid="resize-trace-handle"
            @pointerdown="startResizeTrace"
          />

          <div
            class="trace-pane-wrap"
            :class="{ 'is-flex-grow': useAdaptiveCompactTop }"
            :style="
              useAdaptiveCompactTop
                ? undefined
                : { height: traceCollapsed ? '38px' : traceHeight + 'px' }
            "
          >
            <TracePanel
              :trace="activeTrace"
              :input-error="analyzer.matchedSnapshot.value?.response.inputError"
              :loading="analyzer.loading.value"
              :disabled="playbackDisabled"
              :collapsed="traceCollapsed"
              :current-index="playback.currentIndex.value"
              :current-step="playback.currentStep.value"
              :is-playing="playback.isPlaying.value"
              :speed-ms="playback.speedMs.value"
              :can-step-prev="playback.canStepPrev.value"
              :can-step-next="playback.canStepNext.value"
              @first="playback.first"
              @prev="playback.prev"
              @next="playback.next"
              @last="playback.last"
              @toggle-play="playback.togglePlay"
              @jump-to="playback.jumpTo"
              @set-speed="playback.setSpeed"
              @toggle-collapse="traceCollapsed = !traceCollapsed"
            />
          </div>
        </template>
      </div>
    </main>

    <!-- 底部精简状态与快捷键提示条（Raycast 风格） -->
    <footer class="statusbar">
      <div class="status-left mono">
        <span
          v-if="copyFeedback"
          :class="['copy-toast', copyFeedback.ok ? 'is-ok' : 'is-err']"
          data-testid="copy-feedback"
        >
          {{ copyFeedback.text }}
        </span>
        <template v-else-if="analyzer.matchedSnapshot.value?.response.grammar">
          <span>开始符号 {{ analyzer.matchedSnapshot.value.response.grammar.start }}</span>
          <span class="sep">·</span>
          <span>{{ analyzer.matchedSnapshot.value.response.grammar.nonterminals.length }} 非终结符</span>
          <span class="sep">·</span>
          <span>{{ analyzer.matchedSnapshot.value.response.grammar.terminals.length }} 终结符</span>
          <span class="sep">·</span>
          <span>{{ analyzer.matchedSnapshot.value.response.grammar.productions.length }} 产生式</span>
          <span class="sep">·</span>
          <span>{{ analyzer.matchedSnapshot.value.durationMs }} ms</span>
        </template>
        <span v-else>就绪</span>
      </div>

      <div class="status-right">
        <span class="shortcut-hint"><kbd class="keycap">Ctrl</kbd><kbd class="keycap">↵</kbd> 运行</span>
        <template v-if="showTracePane && playback.hasSteps.value">
          <span class="shortcut-hint"><kbd class="keycap">←</kbd><kbd class="keycap">→</kbd> 步进</span>
          <span class="shortcut-hint"><kbd class="keycap">Space</kbd> 播放</span>
        </template>
      </div>
    </footer>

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

.workbench-shell.is-resizing {
  user-select: none;
}

.topbar {
  height: 46px;
  padding: 0 14px;
  background: var(--bg-surface);
  border-bottom: 1px solid var(--border-subtle);
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 14px;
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
  width: 24px;
  height: 24px;
  border-radius: var(--radius-sm);
  background: var(--accent);
  color: #fff;
}

.brand-name {
  font-weight: 600;
  font-size: 13px;
  letter-spacing: -0.01em;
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
  padding: 4px 12px;
  border: none;
  border-radius: var(--radius-sm);
  background: transparent;
  color: var(--text-secondary);
  font-size: 12px;
  font-weight: 500;
  cursor: pointer;
  white-space: nowrap;
}

.method-tab:hover {
  color: var(--text-primary);
  background: var(--bg-hover);
}

.method-tab.is-active {
  background: var(--bg-surface);
  color: var(--text-primary);
  font-weight: 600;
  box-shadow: var(--shadow-xs);
}

.topbar-actions {
  display: flex;
  align-items: center;
  gap: 6px;
  flex-shrink: 0;
}

.status-pill {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  height: 28px;
  padding: 0 10px;
  border-radius: 999px;
  border: 1px solid var(--border-subtle);
  background: var(--bg-subtle);
  font-size: 11.5px;
  font-weight: 500;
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

.present-btn {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  height: 28px;
  padding: 0 9px;
  border-radius: var(--radius-sm);
  border: 1px solid var(--border-subtle);
  background: var(--bg-surface);
  color: var(--text-secondary);
  font-size: 12px;
  font-weight: 500;
  cursor: pointer;
  white-space: nowrap;
}

.present-btn:hover {
  background: var(--bg-hover);
  color: var(--text-primary);
}

.present-btn.is-active {
  background: var(--accent-soft);
  border-color: var(--accent-border);
  color: var(--accent);
}

.icon-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 28px;
  height: 28px;
  border-radius: var(--radius-sm);
  border: 1px solid var(--border-subtle);
  background: var(--bg-surface);
  color: var(--text-secondary);
  cursor: pointer;
}

.icon-btn:hover:not(:disabled) {
  background: var(--bg-hover);
  color: var(--text-primary);
}

.icon-btn:disabled {
  opacity: 0.4;
  cursor: not-allowed;
}

.workspace-body {
  flex: 1;
  min-height: 0;
  display: flex;
  overflow: hidden;
}

.collapsed-rail {
  width: 44px;
  flex-shrink: 0;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 12px;
  padding: 10px 0;
  background: var(--bg-surface);
  border-right: 1px solid var(--border-subtle);
}

.rail-label {
  writing-mode: vertical-rl;
  font-size: 11.5px;
  color: var(--text-muted);
  letter-spacing: 0.1em;
}

.left-pane {
  flex-shrink: 0;
  display: flex;
  flex-direction: column;
  min-height: 0;
  background: var(--bg-surface);
}

.resize-handle-v {
  width: 5px;
  flex-shrink: 0;
  cursor: col-resize;
  background: transparent;
  border-left: 1px solid var(--border-subtle);
  transition: background-color 150ms ease;
}

.resize-handle-v:hover {
  background: var(--accent-soft);
  border-left-color: var(--accent);
}

.resize-handle-h {
  height: 5px;
  flex-shrink: 0;
  cursor: row-resize;
  background: transparent;
  border-top: 1px solid var(--border-subtle);
  transition: background-color 150ms ease;
}

.resize-handle-h:hover {
  background: var(--accent-soft);
  border-top-color: var(--accent);
}

.pane-toolbar {
  display: flex;
  align-items: center;
  gap: 5px;
  padding: 8px 10px;
  background: var(--bg-subtle);
  border-bottom: 1px solid var(--border-subtle);
}

.example-select {
  flex: 1;
  min-width: 0;
  height: 28px;
  padding: 0 8px;
  border-radius: var(--radius-sm);
  border: 1px solid var(--border-strong);
  background: var(--bg-surface);
  font-size: 12px;
  cursor: pointer;
}

.tool-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 4px;
  height: 28px;
  padding: 0 8px;
  border-radius: var(--radius-sm);
  border: 1px solid var(--border-subtle);
  background: var(--bg-surface);
  color: var(--text-secondary);
  font-size: 12px;
  cursor: pointer;
  white-space: nowrap;
}

.tool-btn.icon-only {
  width: 28px;
  padding: 0;
}

.tool-btn:hover {
  background: var(--bg-hover);
  color: var(--text-primary);
}

.editor-section {
  flex: 1;
  min-height: 0;
  padding: 10px 12px;
  display: flex;
  flex-direction: column;
  gap: 7px;
}

.editor-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.editor-title-group {
  display: flex;
  align-items: center;
  gap: 6px;
  min-width: 0;
}

.file-chip {
  font-size: 11px;
  padding: 1px 6px;
  border-radius: var(--radius-xs);
  background: var(--accent-soft);
  color: var(--accent);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  max-width: 140px;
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
  padding: 1px 6px;
  border-radius: var(--radius-xs);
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

.line-diag-bar {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 6px 9px;
  border-radius: var(--radius-sm);
  border: 1px solid var(--err-border);
  background: var(--err-bg);
  color: var(--err-text);
  font-size: 12px;
}

.symbol-index {
  padding: 9px 12px;
  border-top: 1px solid var(--border-subtle);
  background: var(--bg-surface);
  display: flex;
  flex-direction: column;
  gap: 6px;
  flex-shrink: 0;
}

.symbol-index-row {
  display: flex;
  align-items: baseline;
  gap: 8px;
}

.symbol-index-label {
  font-size: 11px;
  font-weight: 600;
  color: var(--text-muted);
  width: 48px;
  flex-shrink: 0;
}

.symbol-chips {
  display: flex;
  flex-wrap: wrap;
  gap: 4px;
  min-width: 0;
}

.sym-chip {
  display: inline-flex;
  align-items: center;
  padding: 1px 6px;
  border-radius: var(--radius-xs);
  border: 1px solid var(--border-subtle);
  background: var(--bg-subtle);
  color: var(--text-secondary);
  font-size: 11.5px;
}

.sym-chip.is-nt {
  color: var(--cfg-nt);
  background: var(--accent-soft);
  border-color: var(--accent-border);
  cursor: pointer;
}

.sym-chip.is-nt.is-start {
  font-weight: 700;
  border-color: var(--accent);
}

.input-section {
  padding: 10px 12px 12px;
  border-top: 1px solid var(--border-subtle);
  background: var(--bg-subtle);
  display: flex;
  flex-direction: column;
  gap: 8px;
  flex-shrink: 0;
}

.token-input {
  width: 100%;
  height: 32px;
  padding: 0 10px;
  border-radius: var(--radius-sm);
  border: 1px solid var(--border-strong);
  background: var(--bg-surface);
  font-size: 12.5px;
}

.token-input:focus {
  outline: none;
  border-color: var(--accent);
  box-shadow: 0 0 0 2px var(--accent-ring);
}

.token-input:disabled {
  background: var(--bg-subtle);
  color: var(--text-faint);
  cursor: not-allowed;
}

.run-bar {
  display: flex;
  align-items: center;
  gap: 8px;
}

.run-btn {
  flex: 1;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  height: 32px;
  padding: 0 14px;
  border-radius: var(--radius-sm);
  border: none;
  background: var(--accent);
  color: #fff;
  font-size: 12.5px;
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

.right-pane {
  flex: 1;
  min-width: 0;
  min-height: 0;
  display: flex;
  flex-direction: column;
}

.stale-banner {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  padding: 6px 14px;
  background: var(--warn-bg);
  border-bottom: 1px solid var(--warn-border);
  color: var(--warn-text);
  font-size: 12px;
  flex-shrink: 0;
}

.stale-left {
  display: flex;
  align-items: center;
  gap: 6px;
}

.stale-action {
  padding: 3px 10px;
  border-radius: var(--radius-sm);
  border: 1px solid var(--warn-border);
  background: var(--bg-surface);
  color: var(--warn-text);
  font-size: 11.5px;
  font-weight: 600;
  cursor: pointer;
  white-space: nowrap;
}

.stale-action:hover {
  background: var(--warn-bg);
}

.analysis-pane {
  flex: 1;
  min-height: 0;
  min-width: 0;
  display: flex;
  flex-direction: column;
  background: var(--bg-canvas);
  transition: opacity 150ms ease;
}

.analysis-pane.is-compact-adaptive {
  flex: 0 1 auto;
  max-height: 54%;
}

.analysis-pane.is-stale-surface {
  opacity: 0.72;
}

.analysis-body {
  flex: 1;
  min-height: 0;
  overflow: auto;
  padding: 14px 16px;
  display: flex;
  flex-direction: column;
}

.trace-pane-wrap {
  flex-shrink: 0;
  min-height: 38px;
  min-width: 0;
}

.trace-pane-wrap.is-flex-grow {
  flex: 1 1 auto;
  min-height: 220px;
}

.copy-toast.is-ok {
  color: var(--ok-text);
  font-weight: 500;
}

.copy-toast.is-err {
  color: var(--err-text);
  font-weight: 600;
}

.error-card {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.err-head {
  display: flex;
  align-items: center;
  gap: 8px;
}

.err-code {
  font-size: 11px;
  padding: 1px 6px;
  border-radius: var(--radius-xs);
  border: 1px solid var(--err-border);
  background: var(--bg-surface);
}

.err-msg {
  margin: 0;
  font-weight: 500;
}

.err-hint {
  margin: 0;
  font-size: 12px;
  opacity: 0.88;
}

.err-actions {
  display: flex;
  gap: 8px;
  margin-top: 4px;
}

.retry-btn {
  padding: 5px 11px;
  border-radius: var(--radius-sm);
  border: 1px solid var(--err-border);
  background: var(--bg-surface);
  color: var(--err-text);
  font-size: 12px;
  font-weight: 500;
  cursor: pointer;
}

.retry-btn:hover {
  background: var(--err-bg);
}

.empty-state {
  padding: 36px 20px;
  text-align: center;
  color: var(--text-muted);
  border: 1px dashed var(--border-strong);
  border-radius: var(--radius-md);
  background: var(--bg-surface);
}

.statusbar {
  height: 28px;
  padding: 0 14px;
  background: var(--bg-surface);
  border-top: 1px solid var(--border-subtle);
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  font-size: 11.5px;
  color: var(--text-muted);
  flex-shrink: 0;
}

.status-left {
  display: flex;
  align-items: center;
  gap: 6px;
  overflow: hidden;
  white-space: nowrap;
  text-overflow: ellipsis;
}

.sep {
  color: var(--text-faint);
}

.status-right {
  display: flex;
  align-items: center;
  gap: 12px;
  flex-shrink: 0;
}

.shortcut-hint {
  display: inline-flex;
  align-items: center;
  gap: 4px;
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

@media (max-width: 1020px) {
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

  .workspace-body {
    flex-direction: column;
    overflow: visible;
  }

  .left-pane {
    width: 100% !important;
    border-bottom: 1px solid var(--border-subtle);
  }

  .resize-handle-v,
  .resize-handle-h,
  .statusbar .status-right {
    display: none;
  }

  .editor-wrap {
    height: 220px;
  }

  .trace-pane-wrap {
    height: 320px !important;
  }
}
</style>
