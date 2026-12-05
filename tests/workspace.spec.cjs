const { test, expect } = require('@playwright/test');
const routes = ['index.html', 'inventory.html', 'history.html', 'import.html', 'help.html', 'error.html'];

test('all screens fit desktop and mobile without JS errors, broken assets or auth', async ({ page }) => {
  const errors = [];
  page.on('pageerror', error => errors.push(error.message));
  for (const width of [1440, 768, 390, 320]) {
    await page.setViewportSize({ width, height: 900 });
    for (const route of routes) {
      await page.goto('/' + route);
      await page.evaluate(() => document.fonts.ready);
      expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth), route + ' @ ' + width).toBe(true);
      expect(await page.locator('img').evaluateAll(nodes => nodes.every(i => i.complete && i.naturalWidth > 0))).toBe(true);
      await expect(page.locator('input[type="password"], #login-form')).toHaveCount(0);
    }
  }
  expect(errors).toEqual([]);
});

test('standalone error page offers a working return path', async ({ page }) => {
  await page.goto('/error.html');
  await expect(page.getByRole('heading', { name: 'Страница не найдена' })).toBeVisible();
  await page.getByRole('link', { name: 'К рабочему экрану' }).click();
  await expect(page.getByRole('heading', { name: 'Монтажные заявки' })).toBeVisible();
});

test('real file error closes by Escape, close button and confirmation, restoring focus', async ({ page }) => {
  await page.goto('/import.html');
  const trigger = page.getByRole('button', { name: 'Выбрать файл', exact: true });
  const showError = async () => {
    await trigger.focus();
    await page.locator('#dataset-file').setInputFiles({ name: 'invalid.txt', mimeType: 'text/plain', buffer: Buffer.from('not json') });
  };
  const dialog = page.getByRole('dialog', { name: 'Нужен файл JSON' });
  await showError();
  await expect(dialog).toContainText('Выберите файл с расширением .json.');
  await page.keyboard.press('Escape');
  await expect(dialog).not.toBeVisible();
  await expect(trigger).toBeFocused();
  await showError();
  await page.getByRole('button', { name: 'Закрыть окно' }).click();
  await expect(dialog).not.toBeVisible();
  await showError();
  await page.getByRole('button', { name: 'Понятно', exact: true }).click();
  await expect(dialog).not.toBeVisible();
});

test('legacy workspace address redirects to the new entry', async ({ page }) => {
  await page.goto('/workspace.html');
  await expect(page).toHaveURL(/\/(?:index\.html)?$/);
  await expect(page.getByRole('heading', { name: 'Монтажные заявки' })).toBeVisible();
});

test('capture current placeholder screens', async ({ page }, testInfo) => {
  await page.setViewportSize({ width: 1440, height: 1050 });
  for (const route of routes) {
    await page.goto('/' + route);
    await page.evaluate(() => document.fonts.ready);
    await page.screenshot({ path: testInfo.outputPath(route + '.png'), fullPage: true });
  }
  await page.goto('/');
  await page.setViewportSize({ width: 390, height: 844 });
  await page.screenshot({ path: testInfo.outputPath('mobile.png'), fullPage: true });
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
