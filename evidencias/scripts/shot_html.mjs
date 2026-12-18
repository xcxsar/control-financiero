// Uso: node shot_html.mjs <dir_html> <dir_salida>
import { chromium } from 'playwright-core'
import fs from 'node:fs'
import path from 'node:path'

const [dir, outDir] = process.argv.slice(2)
const browser = await chromium.launch({ channel: 'chrome', headless: true })
const page = await browser.newPage({ viewport: { width: 1164, height: 400 } })
for (const f of fs.readdirSync(dir).filter((f) => f.endsWith('.html'))) {
  await page.goto('file://' + path.join(dir, f))
  await page.locator('.wrap').screenshot({ path: path.join(outDir, f.replace('.html', '.png')) })
  console.log('ok', f)
}
await browser.close()
