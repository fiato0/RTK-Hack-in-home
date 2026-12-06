const { test, expect } = require('@playwright/test');

test('uses RT brand tokens and a real local Cyrillic font', async ({ page }) => {
  await page.goto('/');
  await page.evaluate(() => document.fonts.ready);
  expect(await page.evaluate(() => getComputedStyle(document.documentElement).getPropertyValue('--rt-purple').trim())).toBe('#7700ff');
  expect(await page.evaluate(() => document.fonts.check('16px "RT Basis"', 'Резерв материалов'))).toBe(true);
  expect(await page.evaluate(() => [...document.fonts].some(f => f.family === 'RT Basis' && f.status === 'loaded'))).toBe(true);
});

test('brand ribbon loops on every page without a stop button', async ({ page }) => {
  for (const route of ['index.html', 'inventory.html', 'history.html', 'help.html', 'import.html', 'error.html']) {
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
test('keeps RT-style control and card radii with normal heading spacing', async ({ page }) => {
  await page.goto('/');
  expect(await page.locator('.action').first().evaluate(el => getComputedStyle(el).borderRadius)).toBe('12px');
  expect(await page.locator('.panel').first().evaluate(el => getComputedStyle(el).borderRadius)).toBe('24px');
  expect(await page.locator('h1').evaluate(el => getComputedStyle(el).letterSpacing)).toBe('normal');
  expect(await page.locator('#error-dialog').evaluate(el => getComputedStyle(el).borderRadius)).toBe('24px');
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
