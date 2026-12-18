/**
 * 需已运行 mock-api 与 vite dev（默认 5173）
 * node scripts/capture-screenshots.mjs
 */
import { chromium } from 'playwright'
import { mkdir } from 'node:fs/promises'
import path from 'node:path'

const BASE = process.env.SCREENSHOT_BASE ?? 'http://127.0.0.1:5173'
const OUT = path.resolve(import.meta.dirname, '../../artifacts/screenshots')

async function shot(page, name) {
  const file = path.join(OUT, `${name}.png`)
  await page.screenshot({ path: file, fullPage: true })
  console.log('saved', file)
}

async function main() {
  await mkdir(OUT, { recursive: true })
  const browser = await chromium.launch()
  const page = await browser.newPage({ viewport: { width: 1280, height: 900 } })

  await page.goto(`${BASE}/login`, { waitUntil: 'networkidle' })
  await shot(page, '01-login')

  await page.goto(`${BASE}/register`, { waitUntil: 'networkidle' })
  await shot(page, '02-register')

  await page.getByLabel('邮箱').fill('rodericliu@gmail.com')
  await page.getByLabel('密码').fill('testpass')
  await page.getByRole('button', { name: '注册' }).click()
  await page.waitForSelector('[role="alert"]')
  await shot(page, '03-register-email-reserved')

  await page.goto(`${BASE}/login`, { waitUntil: 'networkidle' })
  await page.getByLabel('邮箱').fill('user@example.com')
  await page.getByLabel('密码').fill('user1234')
  await page.getByRole('button', { name: '登录' }).click()
  await page.waitForURL('**/dashboard')
  await page.waitForLoadState('networkidle')
  await page.getByRole('heading', { name: '短链列表' }).waitFor()
  const firstRow = page.locator('.data-table tbody tr').first()
  await firstRow.waitFor()
  await firstRow.click()
  await page.locator('.chart-card .recharts-bar').first().waitFor({ timeout: 15000 })
  await shot(page, '04-dashboard')

  const chart = page.locator('.chart-card')
  await chart.waitFor()
  await chart.screenshot({
    path: path.join(OUT, '05-dashboard-stats-chart.png'),
  })
  console.log('saved', path.join(OUT, '05-dashboard-stats-chart.png'))

  await page.getByRole('button', { name: '退出' }).click()
  await page.waitForURL('**/login')
  await page.getByLabel('邮箱').fill('admin@example.com')
  await page.getByLabel('密码').fill('admin123')
  await page.getByRole('button', { name: '登录' }).click()
  await page.goto(`${BASE}/admin`, { waitUntil: 'networkidle' })
  await shot(page, '06-admin')

  await browser.close()
}

main().catch((err) => {
  console.error(err)
  process.exit(1)
})