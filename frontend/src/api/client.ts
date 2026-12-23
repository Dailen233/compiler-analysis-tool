import type { AnalyzeRequest, AnalyzeResponse, HealthResponse } from '../types/api'

export class ApiError extends Error {
  readonly status: number
  readonly isNetworkError: boolean

  constructor(message: string, status = 0, isNetworkError = false) {
    super(message)
    this.name = 'ApiError'
    this.status = status
    this.isNetworkError = isNetworkError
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
    throw new ApiError('无法连接后端分析服务（请确认 Go 后端已在 127.0.0.1:8081 启动）', 0, true)
  }

  if (!res.ok) {
    if (res.status >= 500) {
      throw new ApiError(
        `无法连接后端分析服务（代理返回 HTTP ${res.status}，请确认 Go 后端已在 127.0.0.1:8081 启动）`,
        res.status,
        true,
      )
    }
    throw new ApiError(`后端健康检查失败（HTTP ${res.status}）`, res.status, false)
  }

  const data = (await res.json()) as HealthResponse
  return data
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
    throw new ApiError('无法连接后端服务，请检查后端进程是否正在运行', 0, true)
  }

  const durationMs = Math.max(0, Math.round(performance.now() - start))
  let payload: AnalyzeResponse
  try {
    payload = (await res.json()) as AnalyzeResponse
  } catch {
    if (res.status >= 500) {
      throw new ApiError(
        `无法连接后端分析服务（代理返回 HTTP ${res.status}，请确认 Go 后端已在 127.0.0.1:8081 启动）`,
        res.status,
        true,
      )
    }
    throw new ApiError(`后端返回了非 JSON 响应（HTTP ${res.status}）`, res.status, false)
  }

  if (!res.ok) {
    throw new ApiError(payload.error || `请求失败（HTTP ${res.status}）`, res.status, false)
  }

  return { data: payload, durationMs }
}
