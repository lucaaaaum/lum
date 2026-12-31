import { axeViolations, created, en, expect, library, open, screens, test } from './library.js';

test.describe('signed out', () => {
	for (const screen of screens.signedOut) {
		test(`${screen.name} meets WCAG 2.2 AA @axe`, async ({ page }) => {
			await open(page, screen);
			expect(await axeViolations(page)).toEqual([]);
		});
	}
});

test.describe('signed in', () => {
	test.use({ storageState: library.storageState });

	for (const screen of screens.signedIn) {
		test(`${screen.name} meets WCAG 2.2 AA @axe`, async ({ page }) => {
			await open(page, screen);
			expect(await axeViolations(page)).toEqual([]);
		});
	}
});

test.describe('the document screen', () => {
	test.use({ storageState: library.storageState });

	for (const tab of ['shelves', 'document_details', 'settings']) {
		test(`its ${tab} tab meets WCAG 2.2 AA @axe`, async ({ page }) => {
			await open(
				page,
				screens.signedIn.find((screen) => screen.name === 'document')!
			);
			await page.getByRole('tab', { name: en[tab] }).click();
			await expect(page.getByRole('tabpanel', { name: en[tab] })).toBeVisible();
			expect(await axeViolations(page)).toEqual([]);
		});
	}

	test('its accessibility dialog meets WCAG 2.2 AA @axe', async ({ page }) => {
		await open(
			page,
			screens.signedIn.find((screen) => screen.name === 'document')!
		);
		await page.getByRole('button', { name: en.a11y_title }).click();
		await expect(page.getByRole('dialog')).toBeVisible();
		expect(await axeViolations(page)).toEqual([]);
	});
});

test('an open list of options meets WCAG 2.2 AA @axe', async ({ browser }) => {
	const context = await browser.newContext({ storageState: library.storageState });
	const page = await context.newPage();
	await open(
		page,
		screens.signedIn.find((screen) => screen.name === 'system')!
	);
	const field = page.getByRole('combobox', { name: en.user_visibility });
	// Only the open list explains its options, the chosen one included.
	await expect(field).toHaveAccessibleDescription('');
	await field.click();
	await expect(
		page.getByRole('option', {
			name: `${en.user_visibility_public} ${en.user_visibility_public_hint}`
		})
	).toBeVisible();
	expect(await axeViolations(page)).toEqual([]);
	await page.keyboard.press('Escape');
	await expect(field).toBeFocused();
	await context.close();
});

test.describe('themes', () => {
	test.use({ storageState: library.storageState });

	// Paper, the default, goes through every screen above.
	for (const theme of ['desk', 'cabinet', 'plain']) {
		for (const name of ['documents', 'document', 'shelves', 'author', 'settings', 'system']) {
			test(`${name} in the ${theme} theme meets WCAG 2.2 AA @axe`, async ({ page }) => {
				await page.addInitScript((theme) => localStorage.setItem('lum.theme', theme), theme);
				await page.route('**/api/v1/users/me/settings', async (route) => {
					const response = await route.fetch();
					if (route.request().method() !== 'GET') {
						return route.fulfill({ response });
					}
					route.fulfill({ response, json: { ...(await response.json()), theme } });
				});
				await open(
					page,
					screens.signedIn.find((screen) => screen.name === name)!
				);
				await expect(page.locator('html')).toHaveAttribute('data-theme', theme);
				expect(await axeViolations(page)).toEqual([]);
			});
		}
	}
});

test.describe('reader', () => {
	test.use({ storageState: library.storageState });

	for (const palette of ['paper', 'white', 'sepia', 'night']) {
		test(`the ${palette} palette meets WCAG 2.2 AA @axe`, async ({ page }) => {
			await page.addInitScript((profile) => {
				localStorage.setItem('lum.reader.profile', profile);
			}, created().palettes[palette]);
			await open(page, screens.reader);
			await expect(page.frameLocator('#book').locator('h1')).toBeVisible();
			expect(await axeViolations(page)).toEqual([]);
		});
	}

	// The book lies on each theme's bench, whose bars must read as well as the page.
	for (const theme of ['desk', 'cabinet', 'plain']) {
		for (const palette of ['paper', 'night']) {
			test(`the ${palette} palette on the ${theme} theme's bench meets WCAG 2.2 AA @axe`, async ({
				page
			}) => {
				await page.addInitScript(
					([theme, profile]) => {
						localStorage.setItem('lum.theme', theme);
						localStorage.setItem('lum.reader.profile', profile);
					},
					[theme, created().palettes[palette]]
				);
				await page.route('**/api/v1/users/me/settings', async (route) => {
					const response = await route.fetch();
					if (route.request().method() !== 'GET') {
						return route.fulfill({ response });
					}
					route.fulfill({ response, json: { ...(await response.json()), theme } });
				});
				await open(page, screens.reader);
				await expect(page.locator('html')).toHaveAttribute('data-theme', theme);
				await expect(page.frameLocator('#book').locator('h1')).toBeVisible();
				expect(await axeViolations(page)).toEqual([]);
			});
		}
	}

	for (const panel of [
		'annotations',
		'your_reading',
		'reader_contents',
		'book_map',
		'reader_settings'
	]) {
		test(`the ${panel} panel meets WCAG 2.2 AA @axe`, async ({ page }) => {
			await open(page, screens.reader);
			await page.getByRole('banner').getByRole('button', { name: en[panel], exact: true }).click();
			await expect(page.getByRole('dialog')).toBeVisible();
			expect(await axeViolations(page)).toEqual([]);
		});
	}

	test('the profile chooser meets WCAG 2.2 AA @axe', async ({ page }) => {
		await page.addInitScript(() => localStorage.removeItem('lum.reader.profile'));
		await page.goto(screens.reader.path(created())!);
		await expect(page.getByRole('dialog')).toBeVisible();
		expect(await axeViolations(page)).toEqual([]);
	});
});

test.describe('choosing by what is seen', () => {
	test.use({ storageState: library.storageState });

	const settings = screens.signedIn.find((screen) => screen.name === 'settings')!;

	test('the themes on the bar meet WCAG 2.2 AA @axe', async ({ page }) => {
		await open(page, settings);
		await page.getByRole('button', { name: en.appearance }).click();
		await expect(page.getByRole('button', { name: en.theme_cabinet })).toBeVisible();
		expect(await axeViolations(page)).toEqual([]);
	});

	test('the themes in the settings meet WCAG 2.2 AA @axe', async ({ page }) => {
		await open(page, settings);
		await page
			.getByRole('main')
			.getByRole('button', { name: new RegExp(`^${en.theme} `) })
			.click();
		await expect(page.getByRole('dialog', { name: en.theme })).toBeVisible();
		expect(await axeViolations(page)).toEqual([]);
	});

	test('the typefaces and colors of a profile meet WCAG 2.2 AA @axe', async ({ page }) => {
		await page.addInitScript(() => localStorage.removeItem('lum.reader.profile'));
		await page.goto(screens.reader.path(created())!);
		await page.getByRole('button', { name: en.reader_new_profile }).click();
		await page.getByRole('button', { name: new RegExp(`^${en.reader_typeface} `) }).click();
		await expect(page.getByRole('dialog', { name: en.reader_typeface })).toBeVisible();
		expect(await axeViolations(page)).toEqual([]);
		await page.keyboard.press('Escape');
		await page.getByRole('button', { name: new RegExp(`^${en.reader_palette} `) }).click();
		const colors = page.getByRole('dialog', { name: en.reader_palette });
		await colors.getByRole('radio', { name: en.reader_palette_custom }).click();
		await expect(colors.getByRole('slider')).toHaveCount(6);
		expect(await axeViolations(page)).toEqual([]);
	});
});

test.describe('dialogs', () => {
	test.use({ storageState: library.storageState });

	test('the new shelf dialog meets WCAG 2.2 AA @axe', async ({ page }) => {
		await open(
			page,
			screens.signedIn.find((screen) => screen.name === 'shelves')!
		);
		await page.getByRole('main').getByRole('button').first().click();
		await expect(page.getByRole('dialog')).toBeVisible();
		expect(await axeViolations(page)).toEqual([]);
	});

	test('the new group dialog meets WCAG 2.2 AA @axe', async ({ page }) => {
		await open(
			page,
			screens.signedIn.find((screen) => screen.name === 'groups')!
		);
		await page.getByRole('main').getByRole('button').first().click();
		await expect(page.getByRole('dialog')).toBeVisible();
		expect(await axeViolations(page)).toEqual([]);
	});
});
