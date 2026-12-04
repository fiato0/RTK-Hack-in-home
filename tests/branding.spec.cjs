const { test, expect } = require('@playwright/test');

test('uses RT brand tokens and a real local Cyrillic font', async ({ page }) => {
  await page.goto('/');
  await page.evaluate(() => document.fonts.ready);
  expect(await page.evaluate(() => getComputedStyle(document.documentElement).getPropertyValue('--rt-purple').trim())).toBe('#7700ff');
  expect(await page.evaluate(() => document.fonts.check('16px "RT Basis"', 'Резерв материалов'))).toBe(true);
  expect(await page.evaluate(() => [...document.fonts].some(f => f.family === 'RT Basis' && f.status === 'loaded'))).toBe(true);
});

test('brand ribbon loops on every page without a stop button', async ({ page }) => {
  for (const route of ['index.html', 'workspace.html', 'error.html']) {
    await page.goto('/' + route);
    const ribbon = page.getByRole('region', { name: 'СТАНКИН × Ростелеком — учебный проект' });
    await expect(ribbon).toBeVisible();
    await expect(ribbon.locator('.marquee-group')).toHaveCount(2);
    const images = ribbon.locator('img');
    expect(await images.evaluateAll(nodes => nodes.every(i => i.complete && i.naturalWidth > 0))).toBe(true);
    expect(await ribbon.locator('.marquee-track').evaluate(el => getComputedStyle(el).animationIterationCount)).toBe('infinite');
    await expect(ribbon.getByRole('button')).toHaveCount(0);
    expect(await ribbon.locator('.marquee-track').evaluate(el => getComputedStyle(el).animationPlayState)).toBe('running');
  }
});

test('ribbon respects reduced motion and fits a narrow screen', async ({ page }) => {
  await page.emulateMedia({ reducedMotion: 'reduce' });
  await page.setViewportSize({ width: 320, height: 800 });
  await page.goto('/');
  expect(await page.locator('.marquee-track').evaluate(el => getComputedStyle(el).animationName)).toBe('none');
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true);
});
test('uses softer RT-style radii across login, workspace and dialog', async ({ page }) => {
  await page.goto('/');
  expect(await page.locator('.intro').evaluate(el => getComputedStyle(el).borderRadius)).toBe('32px');
  expect(await page.locator('#login').evaluate(el => getComputedStyle(el).borderRadius)).toBe('12px');
  expect(await page.locator('.submit').evaluate(el => getComputedStyle(el).borderRadius)).toBe('12px');
  await page.goto('/workspace.html');
  expect(await page.locator('.panel').first().evaluate(el => getComputedStyle(el).borderRadius)).toBe('24px');
  await page.getByRole('button', { name: 'Пример ошибки' }).click();
  expect(await page.getByRole('dialog').evaluate(el => getComputedStyle(el).borderRadius)).toBe('24px');
});
