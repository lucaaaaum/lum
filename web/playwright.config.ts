import { defineConfig, devices } from '@playwright/test';

const port = Number(process.env.LUM_E2E_PORT ?? 4180);

export default defineConfig({
	testDir: 'e2e',
	globalSetup: './e2e/global-setup.ts',
	fullyParallel: true,
	forbidOnly: !!process.env.CI,
	retries: process.env.CI ? 1 : 0,
	reporter: process.env.CI ? [['list'], ['html', { open: 'never' }]] : 'list',
	use: {
		baseURL: `http://127.0.0.1:${port}`,
		// The whole browser, not its headless shell, which nixpkgs leaves out.
		channel: 'chromium',
		trace: 'retain-on-failure'
	},
	projects: [
		{ name: 'desktop', use: { ...devices['Desktop Chrome'] }, grepInvert: /@touch/ },
		{
			name: 'reduced motion',
			use: { ...devices['Desktop Chrome'], contextOptions: { reducedMotion: 'reduce' } },
			grep: /@axe/
		},
		{
			name: 'dark',
			use: { ...devices['Desktop Chrome'], colorScheme: 'dark' },
			grep: /@axe|@theme/
		},
		{ name: 'touch', use: { ...devices['Pixel 7'] }, grep: /@touch/ }
	],
	webServer: {
		command: './e2e/serve.sh',
		url: `http://127.0.0.1:${port}/api/v1/server`,
		env: { LUM_E2E_PORT: String(port) },
		timeout: 300_000,
		reuseExistingServer: false
	}
});
