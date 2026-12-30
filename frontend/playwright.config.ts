import { defineConfig } from '@playwright/test'
export default defineConfig({
  testDir: './e2e',
  outputDir: '../.build/results',
  retries: 0,
  workers: 1,
  timeout: 60000,
  expect: { timeout: 7000 },
  reporter: 'list',
  use: {
    baseURL: 'http://127.0.0.1:18097',
    viewport: { width: 1366, height: 860 },
    screenshot: 'only-on-failure',
    launchOptions: { args: ['--no-proxy-server'] },
    channel: process.env.TEST_CHANNEL || 'chrome',
  },
})
