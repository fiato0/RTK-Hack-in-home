const { test, expect } = require('@playwright/test');

test('uses consistent vector arrows instead of diagonal text glyphs', async ({ page }) => {
  await page.goto('/');
  await expect(page.locator('svg.arrow')).toHaveCount(3);
  await expect(page.locator('body')).not.toContainText('↗');
  const arrow = page.locator('.submit svg.arrow');
  await expect(arrow).toBeVisible();
  const box = await arrow.boundingBox();
  expect(box.width).toBe(18);
  expect(box.height).toBe(18);
});

test('blocks empty credentials with native form validation', async ({ page }) => {
  await page.goto('/');
  await page.getByRole('button', { name: 'Войти', exact: true }).click();
  await expect(page.getByLabel('User ID', { exact: true })).toBeFocused();
  expect(await page.locator('form').evaluate(form => form.checkValidity())).toBe(false);
});

test('explains that authorization is not connected without sending credentials', async ({ page }) => {
  await page.goto('/');
  const requests = [];
  page.on('request', request => requests.push(request.url()));
  await page.getByLabel('User ID', { exact: true }).fill('test-user');
  await page.getByLabel('Пароль', { exact: true }).fill('not-a-real-password');
  await page.getByRole('button', { name: 'Войти', exact: true }).click();
  await expect(page.getByRole('status')).toHaveText('Авторизация пока не подключена. Это только форма входа.');
  expect(requests).toEqual([]);
  expect(await page.evaluate(() => localStorage.length + sessionStorage.length)).toBe(0);
});

test('shows a basic accessible login form', async ({ page }) => {
  await page.goto('/');
  await expect(page.getByRole('heading', { name: 'Вход в систему' })).toBeVisible();
  await expect(page.getByLabel('User ID', { exact: true })).toBeVisible();
  await expect(page.getByLabel('Пароль', { exact: true })).toHaveAttribute('type', 'password');
  await expect(page.getByRole('button', { name: 'Войти', exact: true })).toBeVisible();
});
