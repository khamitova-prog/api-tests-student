import { defineConfig, devices } from '@playwright/test';
import { baseURL } from './configs/environment.js';

export default defineConfig({
  testDir: './tests',
  workers: 1,
  retries: 0,
  reporter: [['list'], ['html', { open: 'never' }]],
  use: {
    ...devices['Desktop Chrome'],
    baseURL,
    testIdAttribute: 'data-marker',
  },
});
