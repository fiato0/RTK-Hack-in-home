const { test, expect } = require('@playwright/test');

test('requests screen does not expose a sample error', async ({ page }) => {
  await page.goto('/');
  await expect(page.getByRole('button', { name: 'Пример ошибки', exact: true })).toHaveCount(0);
});

test('tabs slide the highlight without reloading the document or animating content', async ({ page }) => {
  await page.emulateMedia({ reducedMotion: 'no-preference' });
  await page.goto('/');
  await page.evaluate(() => { window.savedNav = document.querySelector('.app-nav'); window.savedRibbon = document.querySelector('.marquee-track'); });
  const indicator = page.locator('.nav-indicator');
  await expect(indicator).toBeVisible();
  const before = await indicator.evaluate(el => getComputedStyle(el).transform);
  for (const [label, heading] of [['Остатки', 'Складские остатки'], ['История', 'История операций'], ['Помощь', 'Как устроен резерв'], ['Заявки', 'Монтажные заявки']]) {
    await page.getByRole('navigation').getByRole('link', { name: label, exact: true }).click();
    await expect(page.locator('h1')).toHaveText(heading);
    expect(await page.evaluate(() => window.savedNav === document.querySelector('.app-nav') && window.savedRibbon === document.querySelector('.marquee-track'))).toBe(true);
    await expect(page.locator('main')).toHaveCSS('animation-name', 'none');
    await expect(page.getByRole('navigation').getByRole('link', { name: label, exact: true })).toHaveAttribute('aria-current', 'page');
    if (label === 'Остатки') await expect.poll(() => indicator.evaluate(el => getComputedStyle(el).transform)).not.toBe(before);
  }
  await expect(indicator).toHaveCSS('transition-duration', '0.32s, 0.32s, 0.16s');
});

test('navigation is a single rounded capsule in brand colors at desktop and mobile widths', async ({ page }) => {
  for (const width of [1440, 390, 320]) {
    await page.setViewportSize({ width, height: 900 });
    await page.goto('/');
    const nav = page.locator('.app-nav');
    await expect(nav).toHaveCSS('border-radius', '999px');
    await expect(nav).toHaveCSS('background-color', 'rgb(240, 231, 255)');
    await expect(nav.locator('.nav-indicator')).toHaveCSS('background-color', 'rgb(119, 0, 255)');
    const boxes = await nav.locator('a').evaluateAll(nodes => nodes.map(n => { const r = n.getBoundingClientRect(); return { top: r.top, right: r.right }; }));
    expect(new Set(boxes.map(b => b.top)).size).toBe(1);
    expect(boxes.every(b => b.right <= width - 20)).toBe(true);
  }
});

test('history back and forward update content without a document reload', async ({ page }) => {
  await page.goto('/');
  await page.evaluate(() => window.sameDocument = true);
  await page.getByRole('navigation').getByRole('link', { name: 'Остатки', exact: true }).click();
  await expect(page.locator('h1')).toHaveText('Складские остатки');
  await page.getByRole('navigation').getByRole('link', { name: 'Помощь', exact: true }).click();
  await expect(page.locator('h1')).toHaveText('Как устроен резерв');
  await page.goBack();
  await expect(page.locator('h1')).toHaveText('Складские остатки');
  await page.goForward();
  await expect(page.locator('h1')).toHaveText('Как устроен резерв');
  expect(await page.evaluate(() => window.sameDocument)).toBe(true);
});

test('import controls initialize again after client-side navigation', async ({ page }) => {
  const errors = [];
  page.on('pageerror', e => errors.push(e.message));
  await page.goto('/');
  await page.evaluate(() => window.sameDocument = true);
  for (let i = 0; i < 2; i++) {
    await page.getByRole('link', { name: 'Загрузить JSON', exact: true }).click();
    await expect(page.locator('h1')).toHaveText('Загрузка данных');
    await page.locator('#dataset-file').setInputFiles({ name: 'invalid.txt', mimeType: 'text/plain', buffer: Buffer.from('invalid') });
    await expect(page.getByRole('dialog')).toBeVisible();
    await page.getByRole('button', { name: 'Понятно', exact: true }).click();
    await page.getByRole('navigation').getByRole('link', { name: 'Заявки', exact: true }).click();
    await expect(page.locator('h1')).toHaveText('Монтажные заявки');
  }
  expect(await page.evaluate(() => window.sameDocument)).toBe(true);
  expect(errors).toEqual([]);
});

test('reduced motion disables the indicator transition on mobile', async ({ page }) => {
  await page.setViewportSize({ width: 320, height: 844 });
  await page.emulateMedia({ reducedMotion: 'reduce' });
  await page.goto('/');
  await expect(page.locator('.nav-indicator')).toHaveCSS('transition-property', 'none');
  await page.getByRole('navigation').getByRole('link', { name: 'Помощь', exact: true }).click();
  await expect(page.locator('h1')).toHaveText('Как устроен резерв');
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true);
});
test('failed navigation keeps the current screen and allows retry without reloading', async ({ page }) => {
  await page.goto('/');
  await page.evaluate(() => window.sameDocument = true);
  await page.route('**/inventory.html', route => route.abort());
  await page.getByRole('navigation').getByRole('link', { name: 'Остатки', exact: true }).click();
  await expect(page.getByRole('status')).toContainText('Не удалось открыть раздел');
  await expect(page.locator('h1')).toHaveText('Монтажные заявки');
  await expect(page.locator('.app-nav [aria-current]')).toHaveText('Заявки');
  await page.unroute('**/inventory.html');
  await page.getByRole('navigation').getByRole('link', { name: 'Остатки', exact: true }).click();
  await expect(page.locator('h1')).toHaveText('Складские остатки');
  expect(await page.evaluate(() => window.sameDocument)).toBe(true);
});

test('a later tab selection wins over a slow earlier request', async ({ page }) => {
  await page.goto('/');
  let release;
  const gate = new Promise(resolve => { release = resolve; });
  await page.route('**/inventory.html', async route => { await gate; await route.continue().catch(() => {}); });
  await page.getByRole('navigation').getByRole('link', { name: 'Остатки', exact: true }).click();
  await page.getByRole('navigation').getByRole('link', { name: 'Помощь', exact: true }).click();
  await expect(page.locator('h1')).toHaveText('Как устроен резерв');
  release();
  await expect(page.locator('.app-nav [aria-current]')).toHaveText('Помощь');
  await expect(page).toHaveURL(/help\.html$/);
});

//                  _\_.                  ._/_
//               .\'    ```-`\|    |/'-'''    `/.
//             .\'            \|  |/            `/.
//          \.\'               \||/               `/./
//         .'              ._._ || _._.              `.
//        ./             ./'  | || |  `\.             \.
//       /'            .'\ \  / /\ \  / /`.            `\
//      /|            /|  \ \/ /..\ \/ /  |\            |\
//      /|            /  /'   .\||/.   `\  \            |\
//       /|          /` .'.---.    .---.`. '\          |\
//        '/-/|--|-/'  / /     \  /     \ \  `\-|--|\-\`
//                    | /       \/       \ |
//                    | `.   ._()()_.   .' |
//                 _\_\|  `._\.    ./_.'  |/_/_
//             \_\`            \__/            '/_/
//           \`    ____     o   /\   o     ____    '/
//           =   .'`.   o    o /  \ o   o    .'`.   =
//           '/  |   `._____..'    `.._____.'   |  \`
//           -/        \                  /        \-
//            '/-       \       ..       /       -\`
//              '/     _.\      `'      /._     \`      PATRICK
//               '//-''   \     ||     /   ``-\\`
//                         \____/\____/
