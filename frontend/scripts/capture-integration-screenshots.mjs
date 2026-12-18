/**
 * 真实后端联调截图 → artifacts/screenshots/integration/
 * 需: backend :8080、vite dev :5173（APP_BASE_URL=http://127.0.0.1:5173）
 */
import { chromium } from 'playwright'
import { mkdir, readFile } from 'node:fs/promises'
import path from 'node:path'

const DEV_BASE = process.env.SCREENSHOT_BASE ?? 'http://127.0.0.1:5173'
const SAME_PORT_BASE = process.env.SAME_PORT_BASE ?? 'http://127.0.0.1:9080'
const OUT = path.resolve(import.meta.dirname, '../../artifacts/screenshots/integration')
const SESSION_FILE =
  process.env.INTEGRATION_SESSION_FILE ?? '/tmp/gbstudy-integration-session.json'

async function shot(page, name) {
  const file = path.join(OUT, `${name}.png`)
  await page.screenshot({ path: file, fullPage: true })
  console.log('saved', file)
}

async function adminPassword() {
  if (process.env.ADMIN_PASSWORD) return process.env.ADMIN_PASSWORD
  const file = path.resolve(import.meta.dirname, '../../backend/.local/admin-bootstrap-password')
  return readFile(file, 'utf8').then((s) => s.trim())
}

async function waitForChartClickBar(page) {
  await page.waitForFunction(
    () => {
      const rects = document.querySelectorAll(
        '.recharts-bar-rectangle path, .recharts-bar-rectangle rect, .recharts-layer.recharts-bar rect',
      )
      for (const el of rects) {
        const h = Number.parseFloat(el.getAttribute('height') ?? '0')
        if (h > 2) return true
      }
      return false
    },
    { timeout: 25_000 },
  )
}

async function hitShortLink(request, absoluteUrl, times = 3) {
  for (let i = 0; i < times; i++) {
    const res = await request.get(absoluteUrl, { maxRedirects: 0 })
    if (res.status() !== 302 && res.status() !== 301) {
      console.warn('short link hit', absoluteUrl, 'status', res.status())
    }
  }
}

async function captureDevFlow(page, adminPass) {
  const userEmail = process.env.INTEGRATION_USER_EMAIL ?? `ui-${Date.now()}@example.com`
  const userPass = process.env.INTEGRATION_USER_PASSWORD ?? 'UiTestUser1234!'
  const slug = `uiLink${String(Date.now()).slice(-6)}`

  await page.goto(`${DEV_BASE}/login`, { waitUntil: 'networkidle' })
  await shot(page, '01-login')

  await page.goto(`${DEV_BASE}/register`, { waitUntil: 'networkidle' })
  await shot(page, '02-register')

  await page.getByLabel('邮箱').fill('rodericliu@gmail.com')
  await page.getByLabel('密码').fill('testpass1234')
  await page.getByRole('button', { name: '注册' }).click()
  await page.waitForSelector('[role="alert"]')
  await shot(page, '03-register-email-reserved')

  await page.goto(`${DEV_BASE}/register`, { waitUntil: 'networkidle' })
  await page.getByLabel('邮箱').fill(userEmail)
  await page.getByLabel('密码').fill(userPass)
  await page.getByRole('button', { name: '注册' }).click()
  await page.waitForURL('**/dashboard', { timeout: 15000 })

  await page.getByLabel(/原始 URL/).fill('https://example.com/integration-target')
  await page.getByLabel(/自定义别名/).fill(slug)
  await page.getByRole('button', { name: '创建' }).click()
  await page.waitForLoadState('networkidle')
  await page.getByRole('heading', { name: '短链列表' }).waitFor()

  const shortHref = await page.locator('.data-table tbody tr').first().locator('td a').first().getAttribute('href')
  const shortUrl = shortHref ? new URL(shortHref, DEV_BASE).toString() : `${DEV_BASE}/${slug}`
  await hitShortLink(page.request, shortUrl, 3)

  const firstRow = page.locator('.data-table tbody tr').first()
  await firstRow.click()
  await firstRow.click()
  await page.locator('.chart-card').waitFor({ timeout: 20000 })
  await waitForChartClickBar(page)
  await shot(page, '04-dashboard')

  const chart = page.locator('.chart-card')
  await chart.screenshot({ path: path.join(OUT, '05-dashboard-stats-chart.png') })
  console.log('saved', path.join(OUT, '05-dashboard-stats-chart.png'))

  const direct = await page.request.get(shortUrl, { maxRedirects: 0 })
  console.log('dev short link via Vite', shortUrl, '→', direct.status(), direct.headers().location)

  await page.getByRole('button', { name: '退出' }).click()
  await page.waitForURL('**/login')

  await page.goto(`${DEV_BASE}/dashboard`, { waitUntil: 'networkidle' })
  await page.waitForURL('**/login')
  await shot(page, '07-dashboard-guard-login')

  await page.getByLabel('邮箱').fill('rodericliu@gmail.com')
  await page.getByLabel('密码').fill(adminPass)
  await page.getByRole('button', { name: '登录' }).click()
  await page.waitForURL('**/dashboard')

  await page.goto(`${DEV_BASE}/admin`, { waitUntil: 'networkidle' })
  await shot(page, '06-admin')

  const rowForDisable = page
    .locator('.data-table tbody tr')
    .filter({ has: page.locator('.badge-active, .badge:has-text("有效")') })
    .first()
  const disableResp = page.waitForResponse((r) => r.url().includes('/disable'))
  await rowForDisable.getByRole('button', { name: '禁用' }).click()
  const disableRes = await disableResp
  if (!disableRes.ok()) {
    throw new Error(`disable failed: ${disableRes.status()} ${await disableRes.text()}`)
  }
  await page.getByRole('button', { name: '解除禁用' }).first().waitFor({ timeout: 10000 })
  await page.locator('.badge-disabled').first().waitFor({ timeout: 10000 })
  await shot(page, '08-admin-disabled')

  const enableResp = page.waitForResponse((r) => r.url().includes('/enable'))
  await page.getByRole('button', { name: '解除禁用' }).first().click()
  const enableRes = await enableResp
  if (!enableRes.ok()) {
    throw new Error(`enable failed: ${enableRes.status()} ${await enableRes.text()}`)
  }
  await page.locator('.badge-active').first().waitFor({ timeout: 10000 })
  await shot(page, '11-admin-reenabled')

  const session = { userEmail, userPass, slug }
  await import('node:fs/promises').then((fs) => fs.writeFile(SESSION_FILE, JSON.stringify(session)))
  return session
}

async function captureSamePortFlow(page, userEmail, userPass, slug) {
  await page.goto(`${SAME_PORT_BASE}/login`, { waitUntil: 'networkidle' })
  await shot(page, '09-prod-same-port-login')

  await page.getByLabel('邮箱').fill(userEmail)
  await page.getByLabel('密码').fill(userPass)
  await page.getByRole('button', { name: '登录' }).click()
  await page.waitForURL('**/dashboard')

  await page.getByRole('heading', { name: '短链列表' }).waitFor({ timeout: 15000 })
  await shot(page, '10-prod-same-port-dashboard')

  await page.reload({ waitUntil: 'networkidle' })
  await page.getByRole('heading', { name: '我的短链' }).waitFor()
  console.log('same-port hard refresh /dashboard ok', page.url())

  const slugUrl = `${SAME_PORT_BASE}/${slug}`
  const slugRes = await page.request.get(slugUrl, { maxRedirects: 0 })
  console.log('same-port slug', slugUrl, '→', slugRes.status(), slugRes.headers().location)

  await page.goto(`${SAME_PORT_BASE}/admin`, { waitUntil: 'networkidle' })
  await page.waitForURL('**/dashboard')
  console.log('same-port non-admin /admin → dashboard', page.url())

  await page.reload({ waitUntil: 'networkidle' })
  await page.getByRole('heading', { name: '我的短链' }).waitFor()
}

async function main() {
  await mkdir(OUT, { recursive: true })
  const phase = process.env.INTEGRATION_PHASE ?? 'all'
  const browser = await chromium.launch()
  const page = await browser.newPage({ viewport: { width: 1280, height: 900 } })

  if (phase === 'dev' || phase === 'all') {
    const adminPass = await adminPassword()
    const session = await captureDevFlow(page, adminPass)
    console.log('dev capture done', session.userEmail, session.slug)
  }

  if (phase === 'same_port' || phase === 'all') {
    const raw = await readFile(SESSION_FILE, 'utf8')
    const { userEmail, userPass, slug } = JSON.parse(raw)
    await captureSamePortFlow(page, userEmail, userPass, slug)
  }

  await browser.close()
}

main().catch((err) => {
  console.error(err)
  process.exit(1)
})