const { test, expect } = require('@playwright/test');

test('upload placeholder previews a filename without pretending to import', async ({ page }) => {
  await page.goto('/');
  await page.getByRole('link', { name: 'Загрузить JSON', exact: true }).click();
  await expect(page.getByRole('heading', { name: 'Загрузка данных', exact: true })).toBeVisible();
  await page.locator('#dataset-file').setInputFiles({ name: 'example.json', mimeType: 'application/json', buffer: Buffer.from('{"test":true}') });
  await expect(page.locator('#selected-name')).toHaveText('example.json');
  await expect(page.getByText('Файл выбран и ещё не загружен.', { exact: true })).toBeVisible();
  await expect(page.getByRole('button', { name: 'Начать обработку' })).toBeEnabled();
  await page.getByRole('button', { name: 'Убрать файл' }).click();
  await expect(page.locator('#selected-file')).toBeHidden();
});
test('wrong extension opens an error without replacing the selected preview', async ({ page }) => {
  await page.goto('/import.html');
  await page.locator('#dataset-file').setInputFiles({ name: 'previous.json', mimeType: 'application/json', buffer: Buffer.from('{}') });
  await page.locator('#dataset-file').setInputFiles({ name: 'wrong.txt', mimeType: 'text/plain', buffer: Buffer.from('text') });
  await expect(page.getByRole('dialog', { name: 'Нужен файл JSON' })).toBeVisible();
  await page.getByRole('button', { name: 'Понятно', exact: true }).click();
  await expect(page.locator('#selected-name')).toHaveText('previous.json');
});

test('drop zone accepts a file for local preview only', async ({ page }) => {
  await page.goto('/import.html');
  await page.evaluate(() => {
    const transfer = new DataTransfer();
    transfer.items.add(new File(['{}'], 'dropped.json', { type: 'application/json' }));
    document.getElementById('drop-zone').dispatchEvent(new DragEvent('drop', { bubbles: true, cancelable: true, dataTransfer: transfer }));
  });
  await expect(page.locator('#selected-name')).toHaveText('dropped.json');
  await expect(page.getByRole('button', { name: 'Начать обработку' })).toBeEnabled();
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
