import { administrator, en, expect, library, test } from './library.js';

test.describe('sign in', () => {
	test('lets password managers fill it and the user paste', async ({ page }) => {
		await page.goto('/login');
		const username = page.getByLabel(en.username);
		const password = page.getByLabel(en.password);
		await expect(username).toHaveAttribute('autocomplete', 'username');
		await expect(password).toHaveAttribute('autocomplete', 'current-password');
		for (const field of [username, password]) {
			const pasteAllowed = await field.evaluate((element) => {
				const paste = new ClipboardEvent('paste', { bubbles: true, cancelable: true });
				return element.dispatchEvent(paste);
			});
			expect(pasteAllowed).toBe(true);
		}
	});

	test('ties a refused sign-in to both fields and focuses the first', async ({ page }) => {
		await page.goto('/login');
		await page.getByLabel(en.username).fill(administrator.username);
		await page.getByLabel(en.password).fill('not-the-password-at-all');
		await page.getByRole('button', { name: en.sign_in }).click();
		const username = page.getByLabel(en.username);
		await expect(username).toBeFocused();
		await expect(username).toHaveAttribute('aria-invalid', 'true');
		await expect(page.getByLabel(en.password)).toHaveAttribute('aria-invalid', 'true');
		await expect(username).toHaveAccessibleDescription(en.sign_in_failed);
	});

	test('signs in with the keyboard alone', async ({ page }) => {
		await page.goto('/login');
		await page.getByLabel(en.username).focus();
		await page.keyboard.type(administrator.username);
		await page.keyboard.press('Tab');
		await page.keyboard.type(administrator.password);
		await page.keyboard.press('Enter');
		await expect(page).toHaveURL(/\/documents$/);
		await expect(page.locator('h1')).toHaveText(en.documents);
	});
});

test('ties a taken username to its field and focuses it', async ({ page }) => {
	await page.goto('/register');
	await page.getByLabel(en.username).fill(administrator.username);
	await page.getByLabel(en.password, { exact: true }).fill('a password long enough');
	await page.getByRole('main').getByRole('button', { name: en.create_account }).click();
	const username = page.getByLabel(en.username);
	await expect(username).toBeFocused();
	await expect(username).toHaveAttribute('aria-invalid', 'true');
	await expect(username).toHaveAccessibleDescription(en.username_taken);
});

test('the settings are saved with Ctrl+S from inside a field, by a bar that stays on screen', async ({
	browser
}) => {
	const context = await browser.newContext({ storageState: library.storageState });
	const page = await context.newPage();
	await page.goto('/settings/system');
	const save = page.getByRole('button', { name: en.save, exact: true });
	await expect(save).toBeInViewport({ ratio: 1 });
	await expect(save).toBeDisabled();
	const pages = page.getByRole('spinbutton', { name: en.reader_fetch_behind_limit });
	const before = Number(await pages.inputValue());
	for (const value of [before + 1, before]) {
		await pages.fill(String(value));
		await expect(save).toBeEnabled();
		await expect(save).toBeInViewport({ ratio: 1 });
		const saved = page.waitForResponse(
			(response) => response.request().method() === 'PATCH' && response.ok()
		);
		await pages.press('Control+s');
		expect((await (await saved).json()).reader.fetch_behind.value).toBe(value);
		await expect(save).toBeDisabled();
	}
	await context.close();
});
