const { test, expect } = require('@playwright/test');
const fs = require('node:fs');
const path = require('node:path');

for (const width of [1440, 390]) {
  test(`details use the same status badges as request rows at ${width}px`, async ({ page, request }, testInfo) => {
    await page.setViewportSize({ width, height: 1000 });
    const response = await request.post('/api/import', {
      data: fs.readFileSync(path.join(__dirname, '../testdata/demo.json')),
      headers: { 'Content-Type': 'application/json' },
    });
    expect(response.ok()).toBe(true);
    await page.goto('/');
    const details = page.locator('#request-details-body');
    const check = async (id, status, label) => {
      const row = page.locator('.request-row').filter({ has: page.locator('td:first-child', { hasText: id }) });
      await row.click();
      await expect(details.locator('h3')).toHaveText(id);
      const badge = details.locator('dd .row-status');
      await expect(badge).toHaveText(label);
      await expect(badge).toHaveAttribute('data-status', status);
      for (const property of ['color', 'background-color', 'border-radius', 'padding']) {
        const expected = await row.locator('.row-status').evaluate((el, prop) => getComputedStyle(el).getPropertyValue(prop), property);
        await expect(badge).toHaveCSS(property, expected);
      }
      await expect(badge).not.toHaveCSS('background-color', 'rgba(0, 0, 0, 0)');
      expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true);
    };
    await check('R102', 'waiting', 'Ожидает');
    await page.screenshot({ path: testInfo.outputPath('waiting.png'), fullPage: true });
    await check('R101', 'reserved', 'Резерв');
    await details.getByRole('button', { name: 'Отменить резерв' }).click();
    await check('R101', 'cancelled', 'Отменена');
    await check('R102', 'reserved', 'Резерв');
  });
}
