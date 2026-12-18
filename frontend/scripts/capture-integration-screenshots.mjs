/**
 * 真实后端联调截图 → artifacts/screenshots/integration/
 * 需: backend :8080 (APP_BASE_URL=http://localhost:5173)、vite dev :5173
 * 环境变量: INTEGRATION_USER_EMAIL / INTEGRATION_USER_PASSWORD（可选，默认现场注册）
 * ADMIN_PASSWORD（管理员明文，勿写入仓库）
 */
import { chromium } from 'playwright'
import { mkdir, readFile } from 'node:fs/promises'
import path from 'node:path'

const BASE = process.env.SCREENSHOT_BASE ?? 'http://127.0.0.1:5173'
const OUT = path.resolve(import.meta.dirname, '../../artifacts/screenshots/integration')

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

async function main() {
  await mkdir(OUT, { recursive: true })
  const browser = await chromium.launch()
  const page = await browser.newPage({ viewport: { width: 1280, height: 900 } })

  const userEmail =
    process.env.INTEGRATION_USER_EMAIL ?? `ui-${Date.now()}@example.com`
  const userPass = process.env.INTEGRATION_USER_PASSWORD ?? 'UiTestUser1234!'

  await page.goto(`${BASE}/login`, { waitUntil: 'networkidle' })
  await shot(page, '01-login')

  await page.goto(`${BASE}/register`, { waitUntil: 'networkidle' })
  await shot(page, '02-register')

  await page.getByLabel('邮箱').fill('rodericliu@gmail.com')
  await page.getByLabel('密码').fill('testpass1234')
  await page.getByRole('button', { name: '注册' }).click()
  await page.waitForSelector('[role="alert"]')
  await shot(page, '03-register-email-reserved')

  await page.goto(`${BASE}/register`, { waitUntil: 'networkidle' })
  await page.getByLabel('邮箱').fill(userEmail)
  await page.getByLabel('密码').fill(userPass)
  await page.getByRole('button', { name: '注册' }).click()
  await page.waitForURL('**/dashboard', { timeout: 15000 })

  await page.getByLabel(/原始 URL/).fill('https://example.com/integration-target')
  await page.getByLabel(/自定义别名/).fill(`uiLink${String(Date.now()).slice(-6)}`)
  await page.getByRole('button', { name: '创建' }).click()
  await page.waitForLoadState('networkidle')
  await page.getByRole('heading', { name: '短链列表' }).waitFor()

  const shortHref = await page.locator('.data-table tbody tr').first().locator('td a').first().getAttribute('href')
  if (shortHref) {
    const slugPath = new URL(shortHref, BASE).pathname
    await page.request.get(`http://127.0.0.1:8080${slugPath}`)
  }

  const firstRow = page.locator('.data-table tbody tr').first()
  await firstRow.click()
  await page.locator('.chart-card').waitFor({ timeout: 20000 })
  await page.waitForTimeout(800)
  await shot(page, '04-dashboard')

  const chart = page.locator('.chart-card')
  await chart.screenshot({ path: path.join(OUT, '05-dashboard-stats-chart.png') })
  console.log('saved', path.join(OUT, '05-dashboard-stats-chart.png'))

  await page.getByRole('button', { name: '退出' }).click()
  await page.waitForURL('**/login')

  await page.goto(`${BASE}/dashboard`, { waitUntil: 'networkidle' })
  await page.waitForURL('**/login')
  await shot(page, '07-dashboard-guard-login')

  const adminPass = await adminPassword()
  await page.getByLabel('邮箱').fill('rodericliu@gmail.com')
  await page.getByLabel('密码').fill(adminPass)
  await page.getByRole('button', { name: '登录' }).click()
  await page.waitForURL('**/dashboard')

  await page.goto(`${BASE}/admin`, { waitUntil: 'networkidle' })
  await shot(page, '06-admin')

  const disableBtn = page.getByRole('button', { name: '禁用' }).first()
  if (await disableBtn.isVisible()) {
    await disableBtn.click()
    await page.waitForLoadState('networkidle')
    await shot(page, '08-admin-disabled')
  }

  await browser.close()
  console.log('integration user', userEmail)
}

main().catch((err) => {
  console.error(err)
  process.exit(1)
})