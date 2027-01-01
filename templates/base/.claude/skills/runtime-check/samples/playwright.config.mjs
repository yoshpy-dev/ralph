// Playwright's settings for the runtime check of a web app. Copy this file to
// .ralph/local/runtime-check/, next to the *.spec.mjs files with the tests. The
// check (.ralph/local/test.d/runtime-check-web.sh) starts the app, sets the two
// variables, and runs one tagged test for each feature.
import { defineConfig } from '@playwright/test';

export default defineConfig({
  testDir: '.',
  outputDir: process.env.RUNTIME_CHECK_EVIDENCE,
  reporter: 'line',
  // A test that passes at the second try hides a broken feature.
  retries: 0,
  workers: 1,
  forbidOnly: true,
  timeout: 30_000,
  use: {
    baseURL: process.env.RUNTIME_CHECK_URL,
    screenshot: 'only-on-failure',
    trace: 'retain-on-failure',
  },
});
