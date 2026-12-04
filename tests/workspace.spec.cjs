const { test, expect } = require('@playwright/test');

test('new screens fit desktop and mobile without JavaScript errors', async ({ page }) => {
  const errors = [];
  page.on('pageerror', error => errors.push(error.message));
  for (const width of [1440, 390, 320]) {
    await page.setViewportSize({ width, height: 900 });
    for (const route of ['index.html', 'workspace.html', 'error.html']) {
      await page.goto('/' + route);
      expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true);
    }
  }
  await page.setViewportSize({ width: 1440, height: 1000 });
  await page.goto('/workspace.html');
  await page.screenshot({ path: '/Users/roman/.hermes/cache/scratch/rtk-workspace.png', fullPage: true });
  await page.getByRole('button', { name: 'Пример ошибки' }).click();
  await page.screenshot({ path: '/Users/roman/.hermes/cache/scratch/rtk-error-dialog.png', fullPage: true });
  await page.keyboard.press('Escape');
  await page.setViewportSize({ width: 390, height: 844 });
  await page.screenshot({ path: '/Users/roman/.hermes/cache/scratch/rtk-workspace-mobile.png', fullPage: true });
  expect(errors).toEqual([]);
});

test('standalone error page offers a working return path', async ({ page }) => {
  await page.goto('/error.html');
  await expect(page.getByRole('heading', { name: 'Страница не найдена' })).toBeVisible();
  await page.getByRole('link', { name: 'К рабочему экрану' }).click();
  await expect(page.getByRole('heading', { name: 'Монтажные заявки' })).toBeVisible();
});

test('error preview closes with Escape and restores focus', async ({ page }) => {
  await page.goto('/workspace.html');
  const trigger = page.getByRole('button', { name: 'Пример ошибки' });
  await trigger.click();
  const dialog = page.getByRole('dialog', { name: 'Не удалось загрузить файл' });
  await expect(dialog).toBeVisible();
  await expect(dialog).toContainText('Пример сообщения, не реальная ошибка');
  await page.keyboard.press('Escape');
  await expect(dialog).not.toBeVisible();
  await expect(trigger).toBeFocused();
  await trigger.click();
  await page.getByRole('button', { name: 'Понятно', exact: true }).click();
  await expect(dialog).not.toBeVisible();
});

test('unavailable import explains its real prototype status', async ({ page }) => {
  await page.goto('/workspace.html');
  await page.getByRole('button', { name: 'Загрузить JSON' }).click();
  await expect(page.getByRole('dialog', { name: 'Импорт пока не подключён' })).toBeVisible();
});

test('opens an explicitly labeled workspace preview without login', async ({ page }) => {
  await page.goto('/');
  await page.getByRole('link', { name: 'Посмотреть интерфейс' }).click();
  await expect(page).toHaveURL(/workspace\.html$/);
  await expect(page.getByRole('heading', { name: 'Монтажные заявки' })).toBeVisible();
  await expect(page.getByText('Режим прототипа · без авторизации', { exact: true })).toBeVisible();
  await expect(page.getByRole('heading', { name: 'Пока нет заявок' })).toBeVisible();
  await expect(page.getByRole('button', { name: 'Скачать JSON' })).toBeDisabled();
  await page.getByRole('link', { name: 'К экрану входа' }).click();
  await expect(page.getByRole('heading', { name: 'Вход в систему' })).toBeVisible();
});
