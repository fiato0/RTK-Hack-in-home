const { test, expect } = require('@playwright/test');

test('entry opens requests directly without any authorization UI', async ({ page }) => {
  await page.goto('/');
  await expect(page.getByRole('heading', { name: 'Монтажные заявки' })).toBeVisible();
  await expect(page.locator('input[type="password"], #login-form')).toHaveCount(0);
  await expect(page.getByRole('button', { name: 'Войти', exact: true })).toHaveCount(0);
  await expect(page.getByRole('heading', { name: 'Пока нет заявок' })).toBeVisible();
  await expect(page.getByRole('button', { name: 'Скачать JSON' })).toBeDisabled();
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
