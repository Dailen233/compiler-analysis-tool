import type {
  AnalyzeRequest,
  AnalyzeResponse,
  ApiErrorCode,
  ErrorCategory,
  HealthResponse,
} from '../types/api'

export class ApiError extends Error {
  readonly status: number
  readonly category: ErrorCategory
  readonly errorCode?: ApiErrorCode
  readonly errorLine?: number

  constructor(options: {
    message: string
    status?: number
    category: ErrorCategory
    errorCode?: ApiErrorCode
    errorLine?: number
  }) {
    super(options.message)
    this.name = 'ApiError'
    this.status = options.status ?? 0
    this.category = options.category
    this.errorCode = options.errorCode
    this.errorLine = options.errorLine
  }

  get isNetworkError(): boolean {
    return this.category === 'backend_offline' || this.category === 'network_error'
  }
}

export function describeApiError(err: ApiError): { title: string; recoveryHint: string } {
  switch (err.category) {
    case 'backend_offline':
      return {
        title: '后端服务不可用',
        recoveryHint: '请确认 Go 后端服务已在 127.0.0.1:8081 启动（cd backend && go run ./cmd/server），然后点击重试。',
      }
    case 'network_error':
      return {
        title: '网络请求失败',
        recoveryHint: '请检查本地网络或代理配置，稍后点击重新连接并分析。',
      }
    case 'server_error':
      return {
        title: '后端内部错误',
        recoveryHint: '后端返回了未预期的服务端错误，请检查后端进程日志后重试。',
      }
    case 'invalid_grammar':
      return {
        title: err.errorCode === 'grammar_limit_exceeded' ? '文法超出规模限制' : '非法文法定义',
        recoveryHint: err.errorLine
          ? `请修正第 ${err.errorLine} 行文法定义后重新运行分析。`
          : '请对照文法规范修正产生式格式后重新运行分析。',
      }
    default:
      return {
        title: '请求参数错误',
        recoveryHint: '请检查分析方法与输入参数后重试。',
      }
  }
}

export async function checkHealth(signal?: AbortSignal): Promise<HealthResponse> {
  let res: Response
  try {
    res = await fetch('/api/health', {
      method: 'GET',
      headers: { Accept: 'application/json' },
      signal,
    })
  } catch (err) {
    if (err instanceof DOMException && err.name === 'AbortError') {
      throw err
    }
    throw new ApiError({
      message: '无法连接后端分析服务（127.0.0.1:8081 未响应）',
      status: 0,
      category: 'backend_offline',
    })
  }

  const contentType = res.headers.get('content-type') ?? ''
  if (!res.ok) {
    // Vite proxy 上游连接拒绝时会返回 500/502/503/504 且非 JSON
    if (res.status >= 500 && !contentType.includes('application/json')) {
      throw new ApiError({
        message: `后端服务未响应（本地代理返回 HTTP ${res.status}）`,
        status: res.status,
        category: 'backend_offline',
      })
    }
    throw new ApiError({
      message: `后端健康检查返回异常状态（HTTP ${res.status}）`,
      status: res.status,
      category: res.status >= 500 ? 'server_error' : 'request_error',
    })
  }

  try {
    return (await res.json()) as HealthResponse
  } catch {
    throw new ApiError({
      message: '后端健康检查返回了无效响应',
      status: res.status,
      category: 'server_error',
    })
  }
}

export async function analyzeGrammar(
  req: AnalyzeRequest,
  signal?: AbortSignal,
): Promise<{ data: AnalyzeResponse; durationMs: number }> {
  const start = performance.now()
  let res: Response
  try {
    res = await fetch('/api/analyze', {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        Accept: 'application/json',
      },
      body: JSON.stringify(req),
      signal,
    })
  } catch (err) {
    if (err instanceof DOMException && err.name === 'AbortError') {
      throw err
    }
    const online = typeof navigator !== 'undefined' ? navigator.onLine : true
    throw new ApiError({
      message: online
        ? '无法连接后端服务（请检查 127.0.0.1:8081 是否正在运行）'
        : '网络连接已断开，请求未能发出',
      status: 0,
      category: online ? 'backend_offline' : 'network_error',
    })
  }

  const durationMs = Math.max(0, Math.round(performance.now() - start))
  const contentType = res.headers.get('content-type') ?? ''

  let payload: AnalyzeResponse | null = null
  if (contentType.includes('application/json') || res.ok) {
    try {
      payload = (await res.json()) as AnalyzeResponse
    } catch {
      payload = null
    }
  }

  if (!payload) {
    if (res.status >= 500) {
      throw new ApiError({
        message: `无法连接后端分析服务（代理返回 HTTP ${res.status}，上游 Go 服务可能未启动）`,
        status: res.status,
        category: 'backend_offline',
      })
    }
    throw new ApiError({
      message: `后端返回了非 JSON 响应（HTTP ${res.status}）`,
      status: res.status,
      category: 'server_error',
    })
  }

  if (!res.ok) {
    if (res.status >= 500) {
      throw new ApiError({
        message: payload.error || `后端内部错误（HTTP ${res.status}）`,
        status: res.status,
        category: 'server_error',
        errorCode: payload.errorCode,
      })
    }
    const isGrammarIssue =
      payload.errorCode === 'invalid_grammar' ||
      payload.errorCode === 'grammar_limit_exceeded' ||
      typeof payload.errorLine === 'number' ||
      (typeof payload.error === 'string' && payload.error.includes('第 '))

    throw new ApiError({
      message: payload.error || `请求校验失败（HTTP ${res.status}）`,
      status: res.status,
      category: isGrammarIssue ? 'invalid_grammar' : 'request_error',
      errorCode: payload.errorCode,
      errorLine: payload.errorLine,
    })
  }

  return { data: payload, durationMs }
}
