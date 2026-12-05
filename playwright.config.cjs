const { defineConfig } = require('@playwright/test');
module.exports = defineConfig({
  testDir: './tests',
  use: { baseURL: 'http://127.0.0.1:5173', headless: true },
  webServer: { command: 'npm start', url: 'http://127.0.0.1:5173', reuseExistingServer: false, timeout: 120000 },
});
