// Exercise the bundled UI with the exact same offline Go replays as the app.
const { chromium } = require('playwright-core')
const { execFileSync } = require('node:child_process')
const path = require('node:path')
const assert = require('node:assert/strict')
const desktop = path.join(__dirname, '..')
const samples = JSON.parse(
  execFileSync('go', ['run', './preview'], { cwd: desktop, encoding: 'utf8' }),
)
const out = process.env.SESSIONDELTA_SCREENSHOTS
async function main() {
  const browser = await chromium.launch({ headless: true })
  try {
    const page = await browser.newPage({ viewport: { width: 1290, height: 830 }, locale: 'zh-CN' })
    const errors = []
    const requests = []
    page.on('request', (req) => requests.push(req.url()))
    page.on('websocket', () => errors.push('WebSocket opened'))
    page.on('pageerror', (err) => {
      errors.push(err.message)
      console.error(err.message)
    })
    await page.route('**/*', (route) => {
      const name = new URL(route.request().url()).pathname.slice(1) || 'index.html'
      if (!['index.html', 'app.css', 'app.js'].includes(name)) return route.abort()
      return route.fulfill({ path: path.join(desktop, 'dist', name) })
    })
    await page.addInitScript((samples) => {
      const events = {}
      let value = samples.demo
      window.nextReading = () => {
        value = structuredClone(samples.shared)
        events.sample()
      }
      window.privateFixture = () => {
        value = structuredClone(samples.demo)
        value.mode = 'local'
        value.home = 'SD_CANARY_PATH'
        value.report.groups = Array.from({ length: 101 }, (_, i) => {
          const g = structuredClone(value.report.groups[0])
          g.title = 'SD_CANARY_TITLE ' + i
          g.id = 'facade01-1111-4111-8111-' + String(i).padStart(12, '0')
          g.link = 'codex://threads/' + g.id
          g.members[1].id = 'SD_CANARY_SUBTASK' + i
          return g
        })
        value.report.shared[0].id = 'db:SD_CANARY_DB.sqlite'
        value.events[0].id = 'SD_CANARY_EVENT'
        value.report.warnings.SD_CANARY_INTERNAL = 2
        events.sample()
      }
      window.runtime = {
        EventsOn: (name, cb) => {
          events[name] = cb
          return () => {}
        },
        WindowIsMaximised: async () => false,
        ClipboardSetText: async (s) => {
          window.clipped = s
          return true
        },
      }
      window.go = {
        main: {
          App: {
            Get: async () => structuredClone(value),
            Home: async () => 'C:\\example\\.codex',
            Choose: async () => '',
            Example: async (mode) => {
              value = samples[mode]
              events.sample()
            },
            Mute: async () => {
              value.muted = !value.muted
              events.sample()
            },
            Rules: async (growth, low) => {
              if (growth) value.growth_mib = growth
              if (low) value.low_gib = low
              events.sample()
            },
            Connect: async (home, metadata, titles) => {
              value = structuredClone(samples.demo)
              Object.assign(value, {
                home,
                metadata,
                titles,
                mode: 'local',
                history: value.history.slice(0, 1),
                events: [],
              })
              Object.assign(value.report, { status: 'warming_up', complete_minutes: 0 })
              value.report.groups.forEach((g) => delete g.trend)
              if (!metadata) value.report.groups = []
              events.sample()
            },
            Pause: async () => {
              value.paused = !value.paused
              events.sample()
            },
          },
        },
      }
    }, samples)
    const shot = async (name) => {
      await page.waitForTimeout(260)
      if (out) await page.screenshot({ path: path.join(out, name + '.png') })
    }
    const click = async (s) => page.locator(s).first().click({ timeout: 3000 })
    const byText = async (text) =>
      page.getByText(text, { exact: true }).first().click({ timeout: 3000 })
    const escape = () => page.keyboard.press('Escape')
    await page.goto('http://sessiondelta.test/')
    await page.locator('.ranks').waitFor({ timeout: 4500 })
    for (const [width, height] of [
      [1290, 830],
      [930, 630],
      [1120, 720],
      [1440, 900],
    ]) {
      await page.setViewportSize({ width, height })
      await shot('overview-' + width)
      const overflow = await page.evaluate(() =>
        [
          ...document.querySelectorAll(
            'main,.scroll,.legend>div,.grid-row,.rank-title,.hero,.drive,.title',
          ),
        ]
          .filter((e) => e.scrollWidth > e.clientWidth + 2)
          .map((e) => e.className),
      )
      assert.deepEqual(overflow, [])
    }
    await page.setViewportSize({ width: 1290, height: 830 })
    assert.match(await page.locator('.measure').textContent(), /4.50/)
    await click('.item')
    await shot('details')
    assert.equal(await page.locator('.node').count(), 4)
    await escape()
    await byText('按占用')
    assert.match(await page.locator('.item').first().textContent(), /18.00/)
    await page.keyboard.press('Control+k')
    await page.waitForSelector('.search input:focus', { timeout: 1500 })
    await page.keyboard.type(samples.demo.report.groups[0].members[1].id.slice(-8))
    assert.equal(await page.locator('.item').count(), 1)
    await click('.item')
    await page.waitForSelector('.highlight')
    await escape()
    await click('.coverage')
    await escape()
    await byText('诊断报告')
    await byText('JSON')
    await byText('复制预览内容')
    const report = await page.evaluate(() => window.clipped)
    const initial = JSON.parse(report)
    assert.ok(initial.rows.length > 0)
    assert.equal(initial.net_5m.total_mib, 4612.22)
    assert.equal(initial.net_5m.reconciled, true)
    for (const row of samples.demo.report.groups) {
      assert.equal(report.includes(row.id) || report.includes(row.title), false)
    }
    // Leave the report open while the bridge delivers a new snapshot.
    await page.evaluate(() => window.nextReading())
    await page.waitForFunction(() => JSON.parse(document.querySelector('.report pre').textContent).net_5m.total_mib === 3072)
    const live = JSON.parse(await page.locator('.report pre').textContent())
    assert.equal(live.net_5m.reconciled, true)
    assert.equal(live.rows[0].net_5m_mib, 0)
    assert.match(await page.locator('.measure').textContent(), /3.00/)
    await byText('复制预览内容')
    assert.deepEqual(JSON.parse(await page.evaluate(() => window.clipped)), live)
    await byText('Markdown')
    assert.match(await page.locator('.report pre').textContent(), /5 分钟净增 \+3.00 GiB/)
    await escape()
    await click('.scenarios button')
    await click('.popover button:nth-of-type(2)')
    await page.waitForSelector('.banner')
    await click('.scenarios button')
    await click('.popover button:nth-of-type(3)')
    await page.waitForSelector('.danger')
    await shot('shared')
    await click('.banner')
    await page.waitForSelector('.log article')
    await click('.text-button')
    await escape()
    await byText('共享存储')
    await click('.item')
    await escape()
    await byText('设置')
    await click('.switch')
    await byText('连接本机')
    await shot('connect')
    await click('.consent .switch')
    await click('.consent .switch:nth-of-type(1)[aria-label="显示本机标题"]')
    await click('.consent .primary')
    await page.waitForSelector('.building')
    await byText('暂停')
    await byText('继续监测')
    await shot('local-mock')
    await byText('设置')
    await page.locator('[aria-label="五分钟增长阈值"]').selectOption('512')
    await page.locator('[aria-label="可用空间阈值"]').selectOption('5')
    await page.getByText(/恢复到 7 GiB/).waitFor({ timeout: 2000 })
    assert.match(await page.locator('.settings').innerText(), /64 MiB/)
    assert.match(await page.locator('.settings').innerText(), /7 GiB/)
    await byText('返回示例')
    await byText('断开并返回示例')
    await page.waitForSelector('.scenarios')
    await page.goto('http://sessiondelta.test/')
    await page.waitForSelector('.ranks')
    await page.evaluate(() => window.privateFixture())
    await byText('会话列表')
    assert.equal(await page.locator('.item').count(), 50)
    await byText('下一页')
    await byText('下一页')
    assert.equal(await page.locator('.item').count(), 1)
    await page.locator('.search input').fill('SD_CANARY_SUBTASK72')
    await page.waitForSelector('.item')
    assert.match(await page.locator('.item').innerText(), /SD_CANARY_TITLE 72/)
    await byText('诊断报告')
    for (const format of ['Markdown', 'JSON']) {
      await byText(format)
      const body = await page.locator('.report pre').textContent()
      assert.doesNotMatch(body, /SD_CANARY|facade01|codex:\/\/|\.sqlite|\b[0-9a-f]{8}-[0-9a-f]{4}-/i)
      await byText('复制预览内容')
      assert.equal(await page.evaluate(() => window.clipped), body)
      if (format === 'JSON') {
        assert.equal(JSON.parse(body).version, require('../package.json').version)
        assert.equal(JSON.parse(body).rows.length, 101 + samples.demo.report.shared.length)
      }
    }
    assert.deepEqual(requests.filter(url => !/^http:\/\/sessiondelta\.test\/(app\.(css|js))?$/.test(url)), [])
    assert.deepEqual(errors, [])
    console.log('Offline UI flows passed')
  } finally {
    await browser.close()
  }
}
main().catch((e) => {
  console.error(e)
  process.exitCode = 1
})
