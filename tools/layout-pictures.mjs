// The pictures of the pile that changes the layout: real screenshots of a product in each of its layouts, as small WebP files.
// Build the demo of the product first (make demo CLIENT=configs/ban-hang), then:
//   node tools/layout-pictures.mjs web/dist-demo web/src/products/banhang/bo-cuc tools/layout-pictures/banhang.json
// The last file says which page shows each layout best: {"wide": {"side": "/"}, "phone": {"side": "/"}}. Run it again whenever the look of a product changes.
// Needs Playwright with its Chromium (PLAYWRIGHT=folder of the package, CHROMIUM=program, when they are not found by themselves).
import { mkdirSync, readFileSync, writeFileSync, existsSync, statSync } from 'node:fs';
import http from 'node:http';
import { createRequire } from 'node:module';
import path from 'node:path';

const [site, out, plan] = process.argv.slice(2); if (!plan) { console.error('usage: node tools/layout-pictures.mjs <built demo> <folder for the pictures> <plan.json>'); process.exit(2); }
const { chromium } = createRequire(import.meta.url)(process.env.PLAYWRIGHT ?? 'playwright'); const pages = JSON.parse(readFileSync(plan, 'utf8'));
const WORDS = { side: 'trai', top: 'ngang', tiles: 'o-lon', split: 'danh-sach', grid: 'bang', dock: 'thanh-noi' };
// the window, then the large picture and the one of the pile
const SIZES = { wide: { window: [1280, 800], large: [480, 300], small: [120, 75], ends: '' }, phone: { window: [390, 607], large: [288, 448], small: [56, 87], ends: '-dt' } };
const TYPES = { '.js': 'text/javascript', '.css': 'text/css', '.html': 'text/html', '.wasm': 'application/wasm', '.json': 'application/json', '.svg': 'image/svg+xml', '.webp': 'image/webp', '.woff2': 'font/woff2', '.png': 'image/png' };

const root = path.resolve(site); mkdirSync(out, { recursive: true });
const server = http.createServer((req, res) => { let file = path.join(root, decodeURIComponent(new URL(req.url, 'http://x').pathname)); if (!file.startsWith(root) || !existsSync(file) || statSync(file).isDirectory()) file = path.join(root, 'index.html'); res.setHeader('content-type', TYPES[path.extname(file)] ?? 'application/octet-stream'); res.end(readFileSync(file)); });
await new Promise((ok) => server.listen(0, '127.0.0.1', ok)); const base = 'http://127.0.0.1:' + server.address().port;
const browser = await chromium.launch(process.env.CHROMIUM ? { executablePath: process.env.CHROMIUM } : {});
let total = 0;
for (const [kind, { window: [width, height], large, small, ends }] of Object.entries(SIZES)) {
  const context = await browser.newContext({ viewport: { width, height }, deviceScaleFactor: kind === 'phone' ? 2 : 1, isMobile: kind === 'phone', hasTouch: kind === 'phone', reducedMotion: 'reduce', serviceWorkers: 'block', locale: 'vi-VN', timezoneId: 'Asia/Ho_Chi_Minh' }); const page = await context.newPage();
  await page.addInitScript(() => document.addEventListener('DOMContentLoaded', () => { const css = document.createElement('style'); css.textContent = '.pile { display: none !important; } :root { --pile-room: 0px !important; } *:focus { box-shadow: none !important; }'; document.head.append(css); }));
  for (const [id, at] of Object.entries(pages[kind] ?? {})) {
    await page.goto(`${base}${at}${at.includes('?') ? '&' : '?'}bo-cuc=${WORDS[id]}`); await page.waitForFunction(() => document.querySelector('.app') && ![...document.querySelectorAll('[data-wait], .list-wait')].some((x) => x.offsetParent)); await page.evaluate(() => document.fonts.ready); await page.waitForLoadState('networkidle'); await page.waitForTimeout(900);
    const shot = (await page.screenshot()).toString('base64');
    for (const [name, [w, h], quality] of [[id + ends, large, .82], [id + ends + '-nho', small, .8]]) { // Chromium makes the WebP too, so nothing else has to be installed
      const data = await page.evaluate(async ([shot, w, h, quality]) => {
        const picture = await createImageBitmap(await (await fetch('data:image/png;base64,' + shot)).blob()); let from = picture; let [fw, fh] = [picture.width, picture.height];
        const draw = (w, h) => { const c = document.createElement('canvas'); c.width = w; c.height = h; const g = c.getContext('2d'); g.imageSmoothingQuality = 'high'; g.drawImage(from, 0, 0, fw, fh, 0, 0, w, h); return c; };
        while (fw / 2 > w) { from = draw(Math.round(fw / 2), Math.round(fh / 2)); [fw, fh] = [from.width, from.height]; } // halving keeps small text soft instead of jagged
        return draw(w, h).toDataURL('image/webp', quality).split(',')[1];
      }, [shot, w, h, quality]);
      const file = Buffer.from(data, 'base64'); writeFileSync(path.join(out, name + '.webp'), file); total += file.length; console.log(name.padEnd(16), (file.length / 1024).toFixed(1) + ' KB');
    }
  }
  await context.close();
}
await browser.close(); server.close(); console.log('together', (total / 1024).toFixed(0) + ' KB');
