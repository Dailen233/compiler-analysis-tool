import { computed, getCurrentScope, onScopeDispose, shallowRef } from 'vue'
import { analyzeGrammar, ApiError, checkHealth, describeApiError } from '../api/client'
import { GRAMMAR_EXAMPLES, type GrammarExample } from '../examples/grammars'
import type {
  AnalysisMethod,
  AnalysisSnapshot,
  AnalyzeResponse,
  RequestErrorState,
} from '../types/api'

export type BackendStatus = 'checking' | 'online' | 'offline'

const MAX_IMPORT_BYTES = 100 * 1024 // 100 KB

export function useAnalyzer() {
  const defaultExample = GRAMMAR_EXAMPLES[0]

  const method = shallowRef<AnalysisMethod>(defaultExample.method)
  const grammarText = shallowRef<string>(defaultExample.grammar)
  const inputText = shallowRef<string>(defaultExample.input)
  const selectedExampleId = shallowRef<string>(defaultExample.id)

  const loading = shallowRef(false)
  const snapshot = shallowRef<AnalysisSnapshot | null>(null)
  const errorState = shallowRef<RequestErrorState | null>(null)
  const fileError = shallowRef<string>('')
  const importedFileName = shallowRef<string>('')

  const backendStatus = shallowRef<BackendStatus>('checking')
  const backendMessage = shallowRef<string>('正在检测后端连接...')

  // 双重防竞态：分析请求与健康检查各自拥有独立 AbortController 与单调递增序号
  let activeController: AbortController | null = null
  let requestSeq = 0
  let healthController: AbortController | null = null
  let healthSeq = 0

  const isTransformMethod = computed(
    () => method.value === 'left-recursion' || method.value === 'factor',
  )

  const grammarLineCount = computed(() => {
    if (!grammarText.value.trim()) return 0
    return grammarText.value
      .split('\n')
      .map((l) => l.trim())
      .filter(Boolean).length
  })

  // 严格结果一致性判定：将当前输入状态与已落盘的不可变快照逐项比对
  const isMethodMismatch = computed(
    () => snapshot.value !== null && snapshot.value.method !== method.value,
  )

  const isGrammarDirty = computed(
    () => snapshot.value !== null && snapshot.value.grammarText !== grammarText.value,
  )

  const isInputDirty = computed(
    () =>
      snapshot.value !== null &&
      !isTransformMethod.value &&
      snapshot.value.inputText !== inputText.value,
  )

  const isResultStale = computed(
    () => isMethodMismatch.value || isGrammarDirty.value || isInputDirty.value,
  )

  const staleReason = computed<string>(() => {
    if (!snapshot.value) return ''
    if (isMethodMismatch.value) return '已切换分析方法，当前结果属于先前方法，请重新运行分析'
    if (isGrammarDirty.value && isInputDirty.value) {
      return '文法与待分析符号串均已修改，当前展示的是旧快照，请重新运行分析'
    }
    if (isGrammarDirty.value) return '文法内容已修改，当前展示的是旧快照，请重新运行分析'
    if (isInputDirty.value) return '待分析符号串已修改，当前展示的是旧快照，请重新运行分析'
    return ''
  })

  /**
   * 仅当快照所属算法与当前选中算法一致时才允许展示，彻底杜绝标题/结果/轨迹跨算法错位。
   */
  const matchedSnapshot = computed<AnalysisSnapshot | null>(() => {
    if (!snapshot.value || isMethodMismatch.value) return null
    return snapshot.value
  })

  /**
   * 仅当快照与当前算法、文法、输入完全一致时才允许执行回放交互、导出或应用改写文法。
   */
  const canInteractWithSnapshot = computed(
    () => snapshot.value !== null && !isResultStale.value && !loading.value,
  )

  /**
   * 仅当快照的文法与当前编辑器文本完全一致时，才展示对应的符号索引，避免编辑后残留旧符号。
   */
  const consistentGrammar = computed(() => {
    const snap = matchedSnapshot.value
    if (!snap || isGrammarDirty.value) return null
    return snap.response.grammar ?? null
  })

  /**
   * 仅呈现仍与当前交互状态一致的错误诊断：
   * - 非法文法 / 参数错误：一旦用户修改了出错文法或切换了算法，旧错误自动隐藏；
   * - 后端离线 / 网络 / 服务端错误：保留以便用户点击重试恢复。
   */
  const visibleErrorState = computed<RequestErrorState | null>(() => {
    const err = errorState.value
    if (!err) return null
    if (err.category === 'invalid_grammar' || err.category === 'request_error') {
      if (err.methodAtError !== method.value || err.grammarAtError !== grammarText.value) {
        return null
      }
    }
    return err
  })

  /**
   * 当前仍有效的文法错误行号（用户修改出错文法文本后自动清除旧行高亮）。
   */
  const activeErrorLine = computed<number | undefined>(() => {
    const err = visibleErrorState.value
    if (!err || err.category !== 'invalid_grammar' || !err.errorLine) return undefined
    return err.errorLine
  })

  const activeErrorLineMessage = computed<string>(() => {
    if (!activeErrorLine.value || !visibleErrorState.value) return ''
    return visibleErrorState.value.message
  })

  // 向后兼容便捷计算属性（均派生自唯一数据源 snapshot / visibleErrorState）
  const response = computed<AnalyzeResponse | null>(() => matchedSnapshot.value?.response ?? null)
  const responseMethod = computed<AnalysisMethod | null>(() => matchedSnapshot.value?.method ?? null)
  const durationMs = computed<number | null>(() => matchedSnapshot.value?.durationMs ?? null)
  const requestError = computed<string>(() => visibleErrorState.value?.message ?? '')
  const isNetworkError = computed<boolean>(
    () =>
      visibleErrorState.value?.category === 'backend_offline' ||
      visibleErrorState.value?.category === 'network_error',
  )

  function cancelPendingAnalysis() {
    if (activeController) {
      activeController.abort()
      activeController = null
    }
    requestSeq++
    loading.value = false
  }

  function markBackendOnline() {
    if (healthController) {
      healthController.abort()
      healthController = null
    }
    healthSeq++
    backendStatus.value = 'online'
    backendMessage.value = '后端已连接 (127.0.0.1:8081)'
  }

  function markBackendOffline(message: string) {
    if (healthController) {
      healthController.abort()
      healthController = null
    }
    healthSeq++
    backendStatus.value = 'offline'
    backendMessage.value = message
  }

  function isRequestContextStillMatching(
    reqMethod: AnalysisMethod,
    reqGrammar: string,
    reqInput: string,
  ): boolean {
    if (method.value !== reqMethod) return false
    if (grammarText.value !== reqGrammar) return false
    const currentEffectiveInput =
      reqMethod === 'left-recursion' || reqMethod === 'factor' ? '' : inputText.value
    return currentEffectiveInput === reqInput
  }

  async function refreshHealth() {
    if (healthController) {
      healthController.abort()
    }
    const controller = new AbortController()
    healthController = controller
    const currentHealthSeq = ++healthSeq

    backendStatus.value = 'checking'
    backendMessage.value = '正在检测后端连接...'
    try {
      const res = await checkHealth(controller.signal)
      if (currentHealthSeq !== healthSeq) return
      if (res.status === 'ok') {
        backendStatus.value = 'online'
        backendMessage.value = '后端已连接 (127.0.0.1:8081)'
      } else {
        backendStatus.value = 'offline'
        backendMessage.value = `后端状态异常: ${res.status}`
      }
    } catch (err) {
      if (err instanceof DOMException && err.name === 'AbortError') return
      if (currentHealthSeq !== healthSeq) return
      backendStatus.value = 'offline'
      backendMessage.value = err instanceof Error ? err.message : '后端不可达'
    }
  }

  async function runAnalysis() {
    if (activeController) {
      activeController.abort()
    }
    const controller = new AbortController()
    activeController = controller
    const currentSeq = ++requestSeq

    // 捕获本次请求的不可变输入快照
    const reqMethod = method.value
    const reqGrammar = grammarText.value
    const reqInput = reqMethod === 'left-recursion' || reqMethod === 'factor' ? '' : inputText.value

    loading.value = true
    errorState.value = null
    fileError.value = ''

    try {
      const { data, durationMs: elapsed } = await analyzeGrammar(
        {
          grammar: reqGrammar,
          input: reqInput,
          method: reqMethod,
        },
        controller.signal,
      )
      if (currentSeq !== requestSeq) {
        return
      }
      markBackendOnline()
      snapshot.value = Object.freeze({
        id: currentSeq,
        method: reqMethod,
        grammarText: reqGrammar,
        inputText: reqInput,
        response: data,
        durationMs: elapsed,
        timestamp: Date.now(),
      })
    } catch (err) {
      if (err instanceof DOMException && err.name === 'AbortError') {
        return
      }
      if (currentSeq !== requestSeq) {
        return
      }
      // 关键保护（B6-DEF-01）：若请求在途期间用户已修改文法/输入或切换算法，则丢弃旧错误响应不污染新状态
      if (!isRequestContextStillMatching(reqMethod, reqGrammar, reqInput)) {
        return
      }
      snapshot.value = null
      if (err instanceof ApiError) {
        const desc = describeApiError(err)
        errorState.value = Object.freeze({
          requestId: currentSeq,
          category: err.category,
          title: desc.title,
          message: err.message,
          recoveryHint: desc.recoveryHint,
          status: err.status,
          errorCode: err.errorCode,
          errorLine: err.errorLine,
          methodAtError: reqMethod,
          grammarAtError: reqGrammar,
          inputAtError: reqInput,
        })
        if (err.category === 'backend_offline' || err.category === 'network_error') {
          markBackendOffline(err.message)
        }
      } else {
        errorState.value = Object.freeze({
          requestId: currentSeq,
          category: 'network_error',
          title: '未知请求错误',
          message: err instanceof Error ? err.message : '未知请求错误',
          recoveryHint: '请检查控制台输出后重试。',
          status: 0,
          methodAtError: reqMethod,
          grammarAtError: reqGrammar,
          inputAtError: reqInput,
        })
      }
    } finally {
      if (currentSeq === requestSeq) {
        loading.value = false
      }
    }
  }

  function applyExample(example: GrammarExample, autoRun = true) {
    cancelPendingAnalysis()
    selectedExampleId.value = example.id
    method.value = example.method
    grammarText.value = example.grammar
    inputText.value = example.input
    fileError.value = ''
    importedFileName.value = ''
    errorState.value = null
    if (autoRun) {
      void runAnalysis()
    }
  }

  function selectMethod(next: AnalysisMethod, autoRun = true) {
    if (method.value === next) return
    cancelPendingAnalysis()
    method.value = next
    errorState.value = null
    if (autoRun && grammarText.value.trim()) {
      void runAnalysis()
    }
  }

  function applyTransformedGrammar(newGrammarText: string, nextMethod: AnalysisMethod = 'll1') {
    if (!canInteractWithSnapshot.value) return
    cancelPendingAnalysis()
    grammarText.value = newGrammarText
    selectedExampleId.value = ''
    importedFileName.value = ''
    method.value = nextMethod
    void runAnalysis()
  }

  async function importGrammarFile(file: File): Promise<boolean> {
    fileError.value = ''
    const allowedExt = /\.(txt|cfg|grammar|bnf)$/i
    if (!allowedExt.test(file.name) && file.type && !file.type.startsWith('text/')) {
      fileError.value = `不支持的文件格式 "${file.name}"，请导入 .txt、.cfg、.grammar 或 .bnf 纯文本文件`
      return false
    }
    if (file.size === 0) {
      fileError.value = `文件 "${file.name}" 内容为空`
      return false
    }
    if (file.size > MAX_IMPORT_BYTES) {
      fileError.value = `文件 "${file.name}" 超过 100 KB 限制`
      return false
    }

    try {
      const content =
        typeof file.text === 'function'
          ? await file.text()
          : await new Promise<string>((resolve, reject) => {
              const reader = new FileReader()
              reader.onload = () => resolve(String(reader.result ?? ''))
              reader.onerror = () => reject(reader.error ?? new Error('read failed'))
              reader.readAsText(file, 'utf-8')
            })
      if (!content.trim()) {
        fileError.value = `文件 "${file.name}" 仅包含空白字符`
        return false
      }
      if (content.includes('\u0000')) {
        fileError.value = `文件 "${file.name}" 包含二进制内容，请提供 UTF-8 纯文本`
        return false
      }
      cancelPendingAnalysis()
      grammarText.value = content.replace(/\r\n/g, '\n').trim()
      selectedExampleId.value = ''
      importedFileName.value = file.name
      errorState.value = null
      return true
    } catch {
      fileError.value = `读取文件 "${file.name}" 失败`
      return false
    }
  }

  function clearWorkspace() {
    cancelPendingAnalysis()
    grammarText.value = ''
    inputText.value = ''
    selectedExampleId.value = ''
    importedFileName.value = ''
    snapshot.value = null
    errorState.value = null
    fileError.value = ''
  }

  if (getCurrentScope()) {
    onScopeDispose(() => {
      cancelPendingAnalysis()
      if (healthController) {
        healthController.abort()
        healthController = null
      }
    })
  }

  return {
    method,
    grammarText,
    inputText,
    selectedExampleId,
    importedFileName,
    loading,
    snapshot,
    matchedSnapshot,
    consistentGrammar,
    isMethodMismatch,
    isGrammarDirty,
    isInputDirty,
    isResultStale,
    staleReason,
    canInteractWithSnapshot,
    errorState,
    visibleErrorState,
    activeErrorLine,
    activeErrorLineMessage,
    durationMs,
    response,
    responseMethod,
    requestError,
    isNetworkError,
    fileError,
    backendStatus,
    backendMessage,
    isTransformMethod,
    grammarLineCount,
    refreshHealth,
    runAnalysis,
    applyExample,
    selectMethod,
    applyTransformedGrammar,
    importGrammarFile,
    clearWorkspace,
  }
}
