#!/usr/bin/env node
/**
 * Compiler Analysis Tool — 仓库内可复现 Chrome CDP 端到端强断言验收脚本
 *
 * 用法：
 *   TARGET_URL=http://127.0.0.1:18086 OUT_DIR=./private/evidence/ui/b7 \
 *     node tests/e2e/browser_acceptance.mjs
 *
 * 说明：
 * - 所有核心功能与边界均执行硬断言（assert），任一失败即以非零退出码终止。
 * - 输出 JSON 明确区分 assertedScenarios（强断言通过）与 visualOnlyScenarios（仅截图视觉检查）。
 * - 离线场景在保留已加载前端页面的情况下，通过 CDP Fetch 拦截 /api/* 模拟上游服务中断，
 *   验证前端真实触发离线诊断与恢复提示（不将访问已死整站误当作离线诊断测试）。
 */
import { spawn } from 'node:child_process'
import fs from 'node:fs/promises'
import path from 'node:path'
import { fileURLToPath } from 'node:url'

const __dirname = path.dirname(fileURLToPath(import.meta.url))
const TARGET_URL = process.env.TARGET_URL || 'http://127.0.0.1:8081/'
const OUT_DIR = process.env.OUT_DIR || path.resolve(__dirname, '../../private/evidence/ui/b7')
const SAMPLE_FILE = path.resolve(__dirname, 'sample.cfg')
const CHROME_BIN = process.env.CHROME_BIN || '/usr/bin/google-chrome'
const CDP_PORT = Number(process.env.CDP_PORT || 9232)

const sleep = (ms) => new Promise((r) => setTimeout(r, ms))

function assert(condition, message) {
  if (!condition) {
    throw new Error(`ASSERTION FAILED: ${message}`)
  }
}

class CDPClient {
  constructor(ws) {
    this.ws = ws
    this.id = 0
    this.pending = new Map()
    this.consoleErrors = []
    this.ignoreConsoleErrors = false
    this.onFetchPaused = null

    ws.addEventListener('message', (ev) => {
      const msg = JSON.parse(ev.data)
      if (msg.id && this.pending.has(msg.id)) {
        const { resolve, reject } = this.pending.get(msg.id)
        this.pending.delete(msg.id)
        if (msg.error) reject(new Error(msg.error.message))
        else resolve(msg.result)
      } else if (msg.method === 'Fetch.requestPaused' && this.onFetchPaused) {
        void this.onFetchPaused(msg.params)
      } else if (msg.method === 'Runtime.consoleAPICalled' && msg.params?.type === 'error') {
        if (!this.ignoreConsoleErrors) {
          this.consoleErrors.push(msg.params.args?.map((a) => a.value ?? a.description).join(' '))
        }
      } else if (msg.method === 'Runtime.exceptionThrown') {
        if (!this.ignoreConsoleErrors) {
          this.consoleErrors.push(msg.params?.exceptionDetails?.text || 'Runtime exception')
        }
      }
    })
  }

  send(method, params = {}) {
    const id = ++this.id
    return new Promise((resolve, reject) => {
      this.pending.set(id, { resolve, reject })
      this.ws.send(JSON.stringify({ id, method, params }))
    })
  }

  async eval(expression) {
    const res = await this.send('Runtime.evaluate', {
      expression,
      awaitPromise: true,
      returnByValue: true,
    })
    if (res.exceptionDetails) {
      throw new Error(`Eval error: ${res.exceptionDetails.text}`)
    }
    return res.result?.value
  }

  async setViewport(width, height, dpr = 1) {
    await this.send('Emulation.setDeviceMetricsOverride', {
      width,
      height,
      deviceScaleFactor: dpr,
      mobile: false,
    })
    await sleep(250)
    return this.eval(`({
      innerWidth: window.innerWidth,
      innerHeight: window.innerHeight,
      dpr: window.devicePixelRatio,
      scrollWidth: document.documentElement.scrollWidth,
      clientWidth: document.documentElement.clientWidth,
      hasOverflow: document.documentElement.scrollWidth > document.documentElement.clientWidth
    })`)
  }

  async screenshot(name) {
    await sleep(200)
    const { data } = await this.send('Page.captureScreenshot', { format: 'png' })
    const filePath = path.join(OUT_DIR, `${name}.png`)
    await fs.writeFile(filePath, Buffer.from(data, 'base64'))
    return filePath
  }

  async waitFor(fnExpr, timeoutMs = 6000) {
    const deadline = Date.now() + timeoutMs
    while (Date.now() < deadline) {
      if (await this.eval(`Boolean(${fnExpr})`)) return true
      await sleep(100)
    }
    throw new Error(`Timed out waiting for: ${fnExpr}`)
  }

  async selectExample(id) {
    await this.eval(`(() => {
      const sel = document.querySelector('[data-testid="example-select"]');
      sel.value = ${JSON.stringify(id)};
      sel.dispatchEvent(new Event('change', { bubbles: true }));
    })()`)
    await sleep(450)
  }

  async click(selector) {
    const ok = await this.eval(`(() => {
      const el = document.querySelector(${JSON.stringify(selector)});
      if (!el) return false;
      el.click();
      return true;
    })()`)
    if (!ok) throw new Error(`Element not found for click: ${selector}`)
    await sleep(300)
  }
}

async function launchChrome() {
  const userDataDir = `/tmp/chrome-e2e-b7-${Date.now()}`
  const proc = spawn(
    CHROME_BIN,
    [
      '--headless=new',
      '--no-sandbox',
      '--disable-gpu',
      '--disable-extensions',
      '--disable-background-networking',
      `--remote-debugging-port=${CDP_PORT}`,
      `--user-data-dir=${userDataDir}`,
      '--window-size=1920,1080',
      'about:blank',
    ],
    { stdio: 'ignore' },
  )

  for (let i = 0; i < 40; i++) {
    try {
      const res = await fetch(`http://127.0.0.1:${CDP_PORT}/json/list`)
      const list = await res.json()
      const page = list.find((t) => t.type === 'page')
      if (page?.webSocketDebuggerUrl) {
        const ws = new WebSocket(page.webSocketDebuggerUrl)
        await new Promise((resolve, reject) => {
          ws.addEventListener('open', resolve, { once: true })
          ws.addEventListener('error', reject, { once: true })
        })
        return { proc, ws, userDataDir }
      }
    } catch {
      // waiting
    }
    await sleep(200)
  }
  proc.kill('SIGTERM')
  throw new Error('Failed to connect to headless Chrome CDP')
}

async function run() {
  await fs.mkdir(OUT_DIR, { recursive: true })
  const { proc, ws, userDataDir } = await launchChrome()
  const cdp = new CDPClient(ws)

  const assertedScenarios = []
  const visualOnlyScenarios = []

  try {
    await cdp.send('Page.enable')
    await cdp.send('DOM.enable')
    await cdp.send('Runtime.enable')

    // 1. 默认 LL(1) 页面 + 三种分辨率无横向溢出断言
    const vp1920 = await cdp.setViewport(1920, 1080, 1)
    await cdp.send('Page.navigate', { url: TARGET_URL })
    await cdp.waitFor(`document.querySelector('[data-testid="trace-status-badge"]')?.textContent?.includes('accepted')`)
    assert(!vp1920.hasOverflow, `1920x1080 horizontal overflow: ${JSON.stringify(vp1920)}`)

    const ll1Default = await cdp.eval(`({
      badge: document.querySelector('[data-testid="trace-status-badge"]')?.textContent?.trim(),
      counter: document.querySelector('[data-testid="playback-counter"]')?.textContent?.trim(),
      rows: document.querySelectorAll('[data-testid^="trace-row-"]').length
    })`)
    assert(ll1Default.badge?.includes('accepted'), `expected LL(1) accepted badge, got ${ll1Default.badge}`)
    assert(ll1Default.counter === '回放：第 1 / 17 步', `expected 17 LL(1) steps, got ${ll1Default.counter}`)
    assert(ll1Default.rows === 17, `expected 17 trace rows, got ${ll1Default.rows}`)
    await cdp.screenshot('01_ll1_default_1920x1080')
    assertedScenarios.push({ name: 'll1_default_and_vp1920', vp: vp1920, ...ll1Default })

    // LL(1) 步进至第 3 步验证预测表联动高亮 M[F, id]
    await cdp.click('[data-testid="playback-next"]')
    await cdp.click('[data-testid="playback-next"]')
    const ll1Linked = await cdp.eval(`({
      counter: document.querySelector('[data-testid="playback-counter"]')?.textContent?.trim(),
      activeFId: document.querySelector('[data-testid="ll1-cell-F-id"]')?.classList.contains('cell-active-link')
    })`)
    assert(ll1Linked.counter === '回放：第 3 / 17 步', `expected step 3, got ${ll1Linked.counter}`)
    assert(ll1Linked.activeFId === true, 'expected M[F, id] cell highlighted on step 3')
    assertedScenarios.push({ name: 'll1_playback_linkage', ...ll1Linked })

    // 1280x800 & 2560x1600 零横向溢出断言
    const vp1280 = await cdp.setViewport(1280, 800, 1)
    assert(!vp1280.hasOverflow, `1280x800 horizontal overflow: ${JSON.stringify(vp1280)}`)
    await cdp.screenshot('02_viewport_1280x800')
    assertedScenarios.push({ name: 'viewport_1280x800_no_overflow', vp: vp1280 })

    const vp2560 = await cdp.setViewport(2560, 1600, 1)
    assert(!vp2560.hasOverflow, `2560x1600 horizontal overflow: ${JSON.stringify(vp2560)}`)
    await cdp.screenshot('03_viewport_2560x1600')
    assertedScenarios.push({ name: 'viewport_2560x1600_no_overflow', vp: vp2560 })

    await cdp.setViewport(1920, 1080, 1)

    // 2. 算符优先预期结果与句柄归约回放联动
    await cdp.selectExample('op-expr')
    await cdp.waitFor(`document.querySelector('[data-testid="trace-status-badge"]')?.textContent?.includes('accepted')`)
    await cdp.click('[data-testid="trace-row-8"]')
    const opInfo = await cdp.eval(`({
      badge: document.querySelector('[data-testid="trace-status-badge"]')?.textContent?.trim(),
      counter: document.querySelector('[data-testid="playback-counter"]')?.textContent?.trim(),
      activeCells: document.querySelectorAll('.cell-active-link').length,
      handleSlots: document.querySelectorAll('.vis-slot.is-handle').length
    })`)
    assert(opInfo.badge?.includes('accepted'), `operator expected accepted, got ${opInfo.badge}`)
    assert(opInfo.counter === '回放：第 9 / 11 步', `operator expected step 9/11, got ${opInfo.counter}`)
    assert(opInfo.activeCells === 1, `operator expected 1 linked matrix cell, got ${opInfo.activeCells}`)
    assert(opInfo.handleSlots === 3, `operator expected 3 handle slots, got ${opInfo.handleSlots}`)
    await cdp.screenshot('04_operator_linked_1920x1080')
    assertedScenarios.push({ name: 'operator_analysis_and_handle_linkage', ...opInfo })

    // 3. LR(0) 预期结果、自动机节点数与回放联动
    await cdp.selectExample('lr0-cc')
    await cdp.waitFor(`document.querySelector('[data-testid="lr0-automaton"]')`)
    await cdp.click('[data-testid="trace-row-2"]')
    const lr0Info = await cdp.eval(`({
      badge: document.querySelector('[data-testid="trace-status-badge"]')?.textContent?.trim(),
      nodeCount: document.querySelectorAll('[data-testid^="lr0-node-"]').length,
      inspectorText: document.querySelector('[data-testid="lr0-state-inspector"]')?.textContent?.trim()
    })`)
    assert(lr0Info.badge?.includes('accepted'), `LR(0) expected accepted, got ${lr0Info.badge}`)
    assert(lr0Info.nodeCount === 7, `LR(0) expected 7 states, got ${lr0Info.nodeCount}`)
    assert(lr0Info.inspectorText?.includes('状态 I2'), `LR(0) expected inspector on state I2, got ${lr0Info.inspectorText}`)
    await cdp.screenshot('05_lr0_automaton_1920x1080')
    assertedScenarios.push({ name: 'lr0_automaton_and_linkage', nodeCount: lr0Info.nodeCount, badge: lr0Info.badge })

    // 4. 演示模式进入与退出断言
    await cdp.click('[data-testid="presentation-toggle"]')
    const enterPres = await cdp.eval(`({
      attr: document.documentElement.getAttribute('data-presentation'),
      overflow: document.documentElement.scrollWidth > document.documentElement.clientWidth
    })`)
    assert(enterPres.attr === 'true', 'expected data-presentation=true on enter')
    assert(!enterPres.overflow, 'presentation mode must not cause horizontal overflow')
    await cdp.screenshot('06_presentation_mode_1920x1080')
    await cdp.click('[data-testid="presentation-toggle"]')
    const exitPres = await cdp.eval(`document.documentElement.getAttribute('data-presentation')`)
    assert(exitPres === 'false', `expected data-presentation=false on exit, got ${exitPres}`)
    assertedScenarios.push({ name: 'presentation_mode_enter_exit', entered: true, exited: true })

    // 5. Markdown / JSON 导出交互断言
    const exportCheck = await cdp.eval(`({
      copyEnabled: !document.querySelector('[data-testid="export-copy-btn"]')?.disabled,
      jsonEnabled: !document.querySelector('[data-testid="export-json-btn"]')?.disabled
    })`)
    assert(exportCheck.copyEnabled && exportCheck.jsonEnabled, 'export buttons should be enabled on consistent snapshot')
    await cdp.click('[data-testid="export-copy-btn"]')
    await cdp.waitFor(`document.querySelector('[data-testid="copy-feedback"]')`)
    const copyFeedback = await cdp.eval(`document.querySelector('[data-testid="copy-feedback"]')?.textContent?.trim()`)
    assert(Boolean(copyFeedback), 'expected visible feedback after clicking copy Markdown button')
    assertedScenarios.push({ name: 'markdown_and_json_export_controls', ...exportCheck, copyFeedback })

    // 6. 左递归消除后继续执行 LL(1) 断言
    await cdp.selectExample('transform-lr')
    await cdp.waitFor(`document.querySelector('[data-testid="apply-transformed-btn"]')`)
    const traceHidden = await cdp.eval(`!document.querySelector('[data-testid="trace-panel"]')`)
    assert(traceHidden, 'trace panel should auto-hide during left-recursion transform')
    await cdp.click('[data-testid="apply-transformed-btn"]')
    await cdp.waitFor(`document.querySelector('[data-testid="ll1-tab-table"]')`)
    const activeTabAfterApply = await cdp.eval(`document.querySelector('.method-tab.is-active')?.textContent?.trim()`)
    assert(activeTabAfterApply === 'LL(1)', `expected LL(1) active after applying transformed grammar, got ${activeTabAfterApply}`)
    assertedScenarios.push({ name: 'left_recursion_apply_and_continue_ll1', traceHidden, activeTabAfterApply })

    // 7. 左公因子提取断言
    await cdp.selectExample('transform-factor')
    await cdp.waitFor(`document.querySelector('[data-testid="apply-transformed-btn"]')`)
    const factorText = await cdp.eval(`document.querySelector('.analysis-body')?.textContent || ''`)
    assert(factorText.includes('已完成左公因子提取'), 'expected successful left factoring banner')
    assert(factorText.includes("S'"), 'expected factored nonterminal S\' in output')
    assertedScenarios.push({ name: 'left_factoring_transform', ok: true })

    // 8. 文件导入内容断言
    const doc = await cdp.send('DOM.getDocument')
    const fileInputNode = await cdp.send('DOM.querySelector', {
      nodeId: doc.root.nodeId,
      selector: '[data-testid="file-input"]',
    })
    await cdp.send('DOM.setFileInputFiles', {
      nodeId: fileInputNode.nodeId,
      files: [SAMPLE_FILE],
    })
    await sleep(500)
    const importInfo = await cdp.eval(`({
      fileChip: document.querySelector('[data-testid="imported-filename"]')?.textContent?.trim(),
      editorText: document.querySelector('.cm-content')?.textContent?.trim()
    })`)
    assert(importInfo.fileChip === 'sample.cfg', `expected fileChip sample.cfg, got ${importInfo.fileChip}`)
    assert(importInfo.editorText === 'S -> a S b | c', `expected imported grammar text, got ${importInfo.editorText}`)
    assertedScenarios.push({ name: 'real_file_import', ...importInfo })

    // 9. 后端 400 非法文法错误场景断言（允许预期 HTTP 400 不计入未预期异常）
    cdp.ignoreConsoleErrors = true
    await cdp.selectExample('invalid-grammar')
    await cdp.waitFor(`document.querySelector('[data-testid="request-error"]')`)
    const grammarErr = await cdp.eval(`({
      category: document.querySelector('[data-testid="request-error"]')?.getAttribute('data-error-category'),
      lineDiag: document.querySelector('[data-testid="editor-line-diagnostic"]')?.textContent?.trim(),
      highlighted: Boolean(document.querySelector('.cm-diag-error-line'))
    })`)
    assert(grammarErr.category === 'invalid_grammar', `expected invalid_grammar, got ${grammarErr.category}`)
    assert(grammarErr.highlighted === true, 'expected CodeMirror error line highlight')
    assert(grammarErr.lineDiag === '第 1 行：空产生式请写 ε', `unexpected line diag: ${grammarErr.lineDiag}`)
    assertedScenarios.push({ name: 'invalid_grammar_400_and_line_highlight', ...grammarErr })

    // 10. 保留已加载前端页面的离线 API 故障断言（模拟后端中断 -> 离线诊断 -> 恢复）
    await cdp.selectExample('ll1-expr')
    await cdp.waitFor(`document.querySelector('[data-testid="trace-status-badge"]')?.textContent?.includes('accepted')`)
    await cdp.send('Fetch.enable', { patterns: [{ urlPattern: '*/api/*' }] })
    cdp.onFetchPaused = async (params) => {
      await cdp.send('Fetch.failRequest', { requestId: params.requestId, errorReason: 'ConnectionRefused' })
    }
    await cdp.click('[data-testid="run-btn"]')
    await cdp.waitFor(`document.querySelector('[data-testid="request-error"]')`)
    const offlineState = await cdp.eval(`({
      pill: document.querySelector('[data-testid="backend-status"]')?.textContent?.trim(),
      category: document.querySelector('[data-testid="request-error"]')?.getAttribute('data-error-category'),
      hasRetry: Boolean(document.querySelector('[data-testid="retry-btn"]'))
    })`)
    assert(offlineState.pill === '后端离线', `expected pill 后端离线, got ${offlineState.pill}`)
    assert(offlineState.category === 'backend_offline', `expected backend_offline, got ${offlineState.category}`)
    assert(offlineState.hasRetry === true, 'expected retry button on offline error')
    await cdp.screenshot('07_in_page_api_offline_1920x1080')

    // 恢复 API 连接并点击「重新连接并分析」验证闭环恢复
    cdp.onFetchPaused = null
    await cdp.send('Fetch.disable')
    await cdp.click('[data-testid="retry-btn"]')
    await cdp.waitFor(`document.querySelector('[data-testid="trace-status-badge"]')?.textContent?.includes('accepted')`)
    const recoveredPill = await cdp.eval(`document.querySelector('[data-testid="backend-status"]')?.textContent?.trim()`)
    assert(recoveredPill === '后端在线', `expected recovered pill 后端在线, got ${recoveredPill}`)
    assertedScenarios.push({ name: 'in_page_offline_and_recovery', ...offlineState, recoveredPill })
    cdp.ignoreConsoleErrors = false

    // 11. 深色主题截图（视觉检查场景）
    await cdp.selectExample('lr0-cc')
    await cdp.click('[data-testid="theme-toggle"]')
    await cdp.screenshot('08_dark_theme_visual_check_1920x1080')
    visualOnlyScenarios.push({ name: 'dark_theme_visual_check', screenshot: '08_dark_theme_visual_check_1920x1080.png' })

    // 12. 零未预期控制台异常断言
    assert(cdp.consoleErrors.length === 0, `unexpected console errors: ${JSON.stringify(cdp.consoleErrors)}`)
    assertedScenarios.push({ name: 'zero_unexpected_console_errors', count: 0 })

    console.log(
      JSON.stringify(
        {
          targetUrl: TARGET_URL,
          passed: true,
          assertedCount: assertedScenarios.length,
          assertedScenarios,
          visualOnlyScenarios,
        },
        null,
        2,
      ),
    )
  } finally {
    ws.close()
    proc.kill('SIGTERM')
    await fs.rm(userDataDir, { recursive: true, force: true }).catch(() => {})
  }
}

run().catch((err) => {
  console.error(err)
  process.exit(1)
})
