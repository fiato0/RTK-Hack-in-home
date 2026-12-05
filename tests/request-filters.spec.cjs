const { test, expect } = require('@playwright/test');
const demo = require('../testdata/demo.json');

test('фильтры заявок работают вместе и сбрасываются', async ({ page }) => {
  const statuses = { R101: 'reserved', R102: 'waiting', R103: 'reserved', R104: 'reserved' };
  await page.route('**/api/state', route => route.fulfill({ json: {
    loaded: true,
    stock: {},
    requests: demo.requests.map(request => ({ ...request, status: statuses[request.id] })),
  } }));
  await page.goto('/');
  const rows = page.locator('#requests-body .request-row');
  await expect(rows).toHaveCount(4);
  await page.getByLabel('Материал', { exact: true }).selectOption('ADAPTER');
  await expect(rows).toHaveCount(3);
  await page.getByLabel('Статус', { exact: true }).selectOption('waiting');
  await expect(rows).toHaveCount(1);
  await expect(rows).toContainText('R102');
  await page.getByLabel('Статус', { exact: true }).selectOption('cancelled');
  await expect(rows).toHaveCount(0);
  await expect(page.locator('#requests-count')).toHaveText('Показано 0 из 4');
  await page.getByRole('button', { name: 'Сбросить фильтры' }).click();
  await expect(rows).toHaveCount(4);
});
