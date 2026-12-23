import { computed, getCurrentScope, onScopeDispose, ref } from 'vue'
import { analyzeGrammar, ApiError, checkHealth } from '../api/client'
import { GRAMMAR_EXAMPLES, type GrammarExample } from '../examples/grammars'
import type { AnalysisMethod, AnalyzeResponse } from '../types/api'

export type BackendStatus = 'checking' | 'online' | 'offline'

const MAX_IMPORT_BYTES = 100 * 1024 // 100 KB

export function useAnalyzer() {
  const defaultExample = GRAMMAR_EXAMPLES[0]

  const method = ref<AnalysisMethod>(defaultExample.method)
  const grammarText = ref<string>(defaultExample.grammar)
  const inputText = ref<string>(defaultExample.input)
  const selectedExampleId = ref<string>(defaultExample.id)

  const loading = ref(false)
  const durationMs = ref<number | null>(null)
  const response = ref<AnalyzeResponse | null>(null)
  const responseMethod = ref<AnalysisMethod | null>(null)
  const requestError = ref<string>('')
  const isNetworkError = ref(false)
  const fileError = ref<string>('')

  const backendStatus = ref<BackendStatus>('checking')
  const backendMessage = ref<string>('正在检测后端连接...')

  // 双重防竞态：AbortController 取消在途请求 + 递增请求序号忽略任何乱序旧响应
  let activeController: AbortController | null = null
  let requestSeq = 0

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

  async function refreshHealth() {
    backendStatus.value = 'checking'
    backendMessage.value = '正在检测后端连接...'
    try {
      const res = await checkHealth()
      if (res.status === 'ok') {
        backendStatus.value = 'online'
        backendMessage.value = '后端已连接 (127.0.0.1:8081)'
      } else {
        backendStatus.value = 'offline'
        backendMessage.value = `后端状态异常: ${res.status}`
      }
    } catch (err) {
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

    loading.value = true
    requestError.value = ''
    isNetworkError.value = false
    fileError.value = ''

    const currentMethod = method.value
    try {
      const { data, durationMs: elapsed } = await analyzeGrammar(
        {
          grammar: grammarText.value,
          input: isTransformMethod.value ? '' : inputText.value,
          method: currentMethod,
        },
        controller.signal,
      )
      if (currentSeq !== requestSeq) {
        return
      }
      response.value = data
      responseMethod.value = currentMethod
      durationMs.value = elapsed
      backendStatus.value = 'online'
      backendMessage.value = '后端已连接 (127.0.0.1:8081)'
    } catch (err) {
      if (err instanceof DOMException && err.name === 'AbortError') {
        return
      }
      if (currentSeq !== requestSeq) {
        return
      }
      response.value = null
      responseMethod.value = null
      durationMs.value = null
      if (err instanceof ApiError) {
        requestError.value = err.message
        isNetworkError.value = err.isNetworkError
        if (err.isNetworkError) {
          backendStatus.value = 'offline'
          backendMessage.value = err.message
        }
      } else {
        requestError.value = err instanceof Error ? err.message : '未知请求错误'
      }
    } finally {
      if (currentSeq === requestSeq) {
        loading.value = false
      }
    }
  }

  function applyExample(example: GrammarExample, autoRun = true) {
    selectedExampleId.value = example.id
    method.value = example.method
    grammarText.value = example.grammar
    inputText.value = example.input
    fileError.value = ''
    if (autoRun) {
      void runAnalysis()
    }
  }

  function selectMethod(next: AnalysisMethod, autoRun = true) {
    if (method.value === next) return
    method.value = next
    if (autoRun && grammarText.value.trim()) {
      void runAnalysis()
    }
  }

  function applyTransformedGrammar(newGrammarText: string, nextMethod: AnalysisMethod = 'll1') {
    grammarText.value = newGrammarText
    selectedExampleId.value = ''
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
      // 简单检测二进制 NUL 字节
      if (content.includes('\u0000')) {
        fileError.value = `文件 "${file.name}" 包含二进制内容，请提供 UTF-8 纯文本`
        return false
      }
      grammarText.value = content.replace(/\r\n/g, '\n').trim()
      selectedExampleId.value = ''
      return true
    } catch {
      fileError.value = `读取文件 "${file.name}" 失败`
      return false
    }
  }

  function clearWorkspace() {
    if (activeController) {
      activeController.abort()
    }
    requestSeq++
    grammarText.value = ''
    inputText.value = ''
    selectedExampleId.value = ''
    response.value = null
    responseMethod.value = null
    requestError.value = ''
    fileError.value = ''
    durationMs.value = null
    loading.value = false
  }

  if (getCurrentScope()) {
    onScopeDispose(() => {
      if (activeController) {
        activeController.abort()
      }
    })
  }

  return {
    method,
    grammarText,
    inputText,
    selectedExampleId,
    loading,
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
