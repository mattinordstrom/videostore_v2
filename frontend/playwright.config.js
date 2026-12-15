import { defineConfig, devices } from '@playwright/test'
import { testDb } from './e2e/db.js'

const apiPort = 18081
const uiPort = 14174

export default defineConfig({
  testDir: 'e2e',
  // Every test resets the same test database, so they can't run side by side.
  workers: 1,
  fullyParallel: false,
  forbidOnly: !!process.env.CI,
  reporter: 'list',
  use: {
    baseURL: `http://localhost:${uiPort}`,
    trace: 'retain-on-failure',
  },
  projects: [{ name: 'chromium', use: { ...devices['Desktop Chrome'] } }],
  webServer: [
    {
      command: 'go run .',
      cwd: '../backend',
      env: { MONGO_DB: testDb, PORT: String(apiPort) },
      url: `http://localhost:${apiPort}/api/movies`,
      timeout: 120_000,
    },
    {
      command: `npm run build && npx vite preview --port ${uiPort} --strictPort`,
      env: { API_URL: `http://localhost:${apiPort}` },
      url: `http://localhost:${uiPort}`,
      timeout: 120_000,
    },
  ],
})
