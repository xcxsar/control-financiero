// Uso: node shot.mjs <spec.json> <dir_salida>
// spec: { user, shots: [{ path, file, actions?: [{fill|click|select|wait, ...}], fullPage? }] }
import { chromium } from 'playwright-core'
import fs from 'node:fs'
import path from 'node:path'

const [specFile, outDir] = process.argv.slice(2)
const spec = JSON.parse(fs.readFileSync(specFile, 'utf8'))
fs.mkdirSync(outDir, { recursive: true })

const browser = await chromium.launch({ channel: 'chrome', headless: true })
const ctx = await browser.newContext({ viewport: { width: 1440, height: 900 }, deviceScaleFactor: 1, locale: 'es-MX', timezoneId: 'America/Mazatlan' })
const page = await ctx.newPage()
page.on('pageerror', (e) => console.error('pageerror', e.message))

const BASE = 'http://localhost:5173/'
await page.goto(BASE + '#/')
await page.getByPlaceholder('nombre@controlfinanciero.local').fill(spec.user)
await page.getByPlaceholder('••••••••').fill('Password123!')
if (spec.loginShot) await page.screenshot({ path: path.join(outDir, spec.loginShot) })
await page.locator('button[type=submit]').click()
await page.waitForFunction(() => !!sessionStorage.length, null, { timeout: 10000 })
await page.waitForTimeout(800)

for (const s of spec.shots) {
  if (s.path) {
    await page.evaluate((p) => { location.hash = p }, s.path)
    await page.waitForLoadState('networkidle')
    await page.waitForTimeout(s.wait ?? 900)
  }
  for (const a of s.actions ?? []) {
    if (a.fill) await page.locator(a.fill).nth(a.nth ?? 0).fill(a.value)
    if (a.download) {
      const [dl] = await Promise.all([page.waitForEvent('download'), page.getByText(a.download, { exact: true }).first().click()])
      await dl.saveAs(path.join(outDir, a.saveAs))
      console.log('download', a.saveAs)
    }
    if (a.click) await page.locator(a.click).first().click()
    if (a.clickText) await page.getByText(a.clickText, { exact: a.exact ?? false }).first().click()
    if (a.select) await page.locator(a.select).first().selectOption(a.value)
    if (a.wait) await page.waitForTimeout(a.wait)
  }
  if (s.file) {
    if (s.fullPage) {
      const h = await page.evaluate(() => document.documentElement.scrollHeight)
      await page.setViewportSize({ width: 1440, height: Math.max(900, h) })
      await page.waitForTimeout(400)
      const h2 = await page.evaluate(() => document.documentElement.scrollHeight)
      if (h2 !== h) await page.setViewportSize({ width: 1440, height: Math.max(900, h2) })
    }
    await page.screenshot({ path: path.join(outDir, s.file) })
    await page.setViewportSize({ width: 1440, height: 900 })
    console.log('ok', s.file)
  }
  if (s.dump) fs.writeFileSync(path.join(outDir, s.dump), await page.content())
}
await browser.close()
