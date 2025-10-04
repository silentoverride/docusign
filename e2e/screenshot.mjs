import { chromium } from '@playwright/test';

(async () => {
  const [url, path] = process.argv.slice(2);
  if (!url || !path) {
    console.error('Usage: node screenshot.mjs <url> <path>');
    process.exit(1);
  }

  const browser = await chromium.launch();
  const page = await browser.newPage();
  await page.goto(url);
  await page.screenshot({ path, fullPage: true });
  await browser.close();
})();