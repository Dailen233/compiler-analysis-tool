#!/usr/bin/env node
/**
 * Compiler Analysis Tool — 仓库内可复现 Chrome CDP 浏览器端到端验收脚本
 *
 * 用法：
 *   TARGET_URL=http://127.0.0.1:18086 OUT_DIR=./private/evidence/ui/b6 \
 *     node tests/e2e/browser_acceptance.mjs
 *
 * 环境变量：
 *   TARGET_URL  待测服务地址（默认 http://127.0.0.1:8081，可指向独立生产程序或 Vite 开发服）
 *   OUT_DIR     截图输出目录（默认 ./private/evidence/ui/b6）
 *   CHROME_BIN  Chrome/Chromium 可执行路径（默认 /usr/bin/google-chrome）
 *   CDP_PORT    CDP 调试端口（默认 9231）
 *   ACCEPT_MODE online（默认全量在线验收）或 offline（后端停服离线验收）
 */
import { spawn } from 'node:child_process'
import fs from 'node:fs/promises'
import path from 'node:path'
import { fileURLToPath } from 'node:url'

const __dirname = path.dirname(fileURLToPath(import.meta.url))
const TARGET_URL = process.env.TARGET_URL || 'http://127.0.0.1:8081/'
const OUT_DIR = process.env.OUT_DIR || path.resolve(__dirname, '../../private/evidence/ui/b6')
const SAMPLE_FILE = path.resolve(__dirname, 'sample.cfg')
const CHROME_BIN = process.env.CHROME_BIN || '/usr/bin/google-chrome'
const CDP_PORT = Number(process.env.CDP_PORT || 9231)

const sleep = (ms) => new Promise((r) => setTimeout(r, ms))

class CDPClient {
  constructor(ws) {
    this.ws = ws
    this.id = 0
    this.pending = new Map()
    this.consoleErrors = []
    ws.addEventListener('message', (ev) => {
      const msg = JSON.parse(ev.data)
      if (msg.id && this.pending.has(msg.id)) {
        const { resolve, reject } = this.pending.get(msg.id)
        this.pending.delete(msg.id)
        if (msg.error) reject(new Error(msg.error.message))
        else resolve(msg.result)
      } else if (msg.method === 'Runtime.consoleAPICalled' && msg.params?.type === 'error') {
        this.consoleErrors.push(msg.params.args?.map((a) => a.value ?? a.description).join(' '))
      } else if (msg.method === 'Runtime.exceptionThrown') {
        this.consoleErrors.push(msg.params?.exceptionDetails?.text || 'Runtime exception')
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
    await sleep(220)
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
  const userDataDir = `/tmp/chrome-e2e-${Date.now()}`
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
  const report = []

  try {
    await cdp.send('Page.enable')
    await cdp.send('DOM.enable')
    await cdp.send('Runtime.enable')

    const mode = process.env.ACCEPT_MODE || 'online'

    if (mode === 'offline') {
      const vp = await cdp.setViewport(1920, 1080, 1)
      await cdp.send('Page.navigate', { url: TARGET_URL })
      await cdp.waitFor(`document.querySelector('[data-testid="backend-status"]')?.textContent?.includes('离线')`)
      await cdp.click('[data-testid="run-btn"]')
      await cdp.waitFor(`document.querySelector('[data-testid="request-error"]')`)
      const errInfo = await cdp.eval(`({
        statusText: document.querySelector('[data-testid="backend-status"]')?.textContent?.trim(),
        category: document.querySelector('[data-testid="request-error"]')?.getAttribute('data-error-category'),
        text: document.querySelector('[data-testid="request-error"]')?.textContent?.trim()
      })`)
      await cdp.screenshot('11_backend_offline_1920x1080')
      console.log(JSON.stringify({ mode, viewport: vp, errInfo }, null, 2))
      return
    }

    // 1. 1920x1080 独立生产版默认 LL(1) 页面（验证 B6 自适应空间分配，无大块死白）
    const vp1920 = await cdp.setViewport(1920, 1080, 1)
    await cdp.send('Page.navigate', { url: TARGET_URL })
    await cdp.waitFor(`document.querySelector('[data-testid="trace-status-badge"]')?.textContent?.includes('accepted')`)
    const adaptiveHeights = await cdp.eval(`({
      analysisH: Math.round(document.querySelector('.analysis-pane')?.getBoundingClientRect().height || 0),
      traceH: Math.round(document.querySelector('.trace-pane-wrap')?.getBoundingClientRect().height || 0),
      badge: document.querySelector('[data-testid="trace-status-badge"]')?.textContent?.trim(),
      counter: document.querySelector('[data-testid="playback-counter"]')?.textContent?.trim()
    })`)
    await cdp.screenshot('01_standalone_ll1_adaptive_1920x1080')
    report.push({ scenario: '01_standalone_ll1_adaptive', vp: vp1920, ...adaptiveHeights })

    // 2. 1280x800 与 2560x1600 多分辨率自适应验证
    const vp1280 = await cdp.setViewport(1280, 800, 1)
    await cdp.screenshot('02_viewport_1280x800')
    report.push({ scenario: '02_viewport_1280x800', vp: vp1280 })

    const vp2560 = await cdp.setViewport(2560, 1600, 1)
    await cdp.screenshot('03_viewport_2560x1600')
    report.push({ scenario: '03_viewport_2560x1600', vp: vp2560 })

    await cdp.setViewport(1920, 1080, 1)

    // 3. 算符优先分析与句柄归约回放
    await cdp.selectExample('op-expr')
    await cdp.waitFor(`document.querySelector('[data-testid="trace-status-badge"]')?.textContent?.includes('accepted')`)
    await cdp.click('[data-testid="trace-row-8"]')
    await cdp.screenshot('04_operator_adaptive_playback_1920x1080')

    // 4. LR(0) 自动机拓扑图（包含 当前 / →目标 / ACC 语义与无穿模弧线）
    await cdp.selectExample('lr0-cc')
    await cdp.waitFor(`document.querySelector('[data-testid="lr0-automaton"]')`)
    await sleep(350)
    await cdp.click('[data-testid="trace-row-2"]')
    await sleep(250)
    await cdp.screenshot('05_lr0_automaton_light_1920x1080')

    // 5. 课堂演示模式（LR(0) 自动机 + 放大投影字号与表格）
    await cdp.click('[data-testid="presentation-toggle"]')
    await sleep(350)
    const presentInfo = await cdp.eval(`({
      attr: document.documentElement.getAttribute('data-presentation'),
      hasOverflow: document.documentElement.scrollWidth > document.documentElement.clientWidth
    })`)
    await cdp.screenshot('06_presentation_mode_lr0_1920x1080')
    report.push({ scenario: '06_presentation_mode', ...presentInfo })

    // 演示模式下快速切换 LL(1) 验证无截断
    await cdp.selectExample('ll1-expr')
    await cdp.click('[data-testid="playback-next"]')
    await cdp.click('[data-testid="playback-next"]')
    await cdp.screenshot('07_presentation_mode_ll1_1920x1080')
    // 退出演示模式恢复原工作台
    await cdp.click('[data-testid="presentation-toggle"]')
    await sleep(250)

    // 6. 文法变换后点击「载入并执行 LL(1)」真实继续分析
    await cdp.selectExample('transform-lr')
    await cdp.waitFor(`document.querySelector('[data-testid="apply-transformed-btn"]')`)
    await cdp.screenshot('08_transform_left_recursion_1920x1080')
    await cdp.click('[data-testid="apply-transformed-btn"]')
    await cdp.waitFor(`document.querySelector('[data-testid="ll1-tab-table"]')`)
    const afterApplyMethod = await cdp.eval(`document.querySelector('.method-tab.is-active')?.textContent?.trim()`)
    report.push({ scenario: '08_transform_apply_and_continue', afterApplyMethod })

    // 7. 文件导入 + 复制反馈 + 冲突与非法文法验证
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
    const importCheck = await cdp.eval(`({
      fileChip: document.querySelector('[data-testid="imported-filename"]')?.textContent?.trim(),
      editorText: document.querySelector('.cm-content')?.textContent?.trim()
    })`)
    report.push({ scenario: '09_file_import', ...importCheck })

    // 8. 较大规模/长文法验证（10 非终结符教学控制流+表达式文法）
    await cdp.selectExample('lr0-conflict')
    await cdp.waitFor(`document.querySelector('[data-testid="trace-status-badge"]')?.textContent?.includes('inconclusive')`)
    await cdp.screenshot('09_lr0_conflict_automaton_1920x1080')

    // 9. 深色主题（LR(0) 自动机演示，用于 README 与验收）
    await cdp.selectExample('lr0-cc')
    await cdp.click('[data-testid="trace-row-2"]')
    await cdp.click('[data-testid="theme-toggle"]')
    await sleep(300)
    await cdp.screenshot('10_dark_theme_lr0_1920x1080')

    report.push({ scenario: 'console_audit', consoleErrors: cdp.consoleErrors })
    console.log(JSON.stringify(report, null, 2))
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
