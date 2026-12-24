import { created, en, expect, library, open, screens, test } from './library.js';

const documentsScreen = screens.signedIn.find((screen) => screen.name === 'documents')!;
const documentScreen = screens.signedIn.find((screen) => screen.name === 'document')!;

test.describe('shortcuts', () => {
	test.use({ storageState: library.storageState });

	test('? opens the cheat sheet, which gives focus back when it closes', async ({ page }) => {
		await open(page, documentsScreen);
		const card = page.locator('a[data-document]').first();
		await card.focus();
		await page.keyboard.press('?');
		const sheet = page.getByRole('dialog', { name: en.shortcuts });
		await expect(sheet).toBeVisible();
		await expect(sheet).toContainText(en.shortcut_search);
		await expect(sheet).toContainText(en.shortcut_move_grid);
		await page.keyboard.press('Escape');
		await expect(sheet).toBeHidden();
		await expect(card).toBeFocused();
	});

	test('the cheat sheet also opens from its control', async ({ page }) => {
		await open(page, documentsScreen);
		const control = page.getByRole('banner').getByRole('button', { name: en.shortcuts });
		await expect(control).toHaveAttribute('aria-keyshortcuts', '?');
		await control.click();
		await expect(page.getByRole('dialog', { name: en.shortcuts })).toBeVisible();
	});

	test('g then s goes to the shelves, and / searches the documents', async ({ page }) => {
		await open(page, documentsScreen);
		await page.locator('h1').focus();
		await page.keyboard.press('g');
		await page.keyboard.press('s');
		await expect(page).toHaveURL(/\/shelves$/);
		await page.keyboard.press('/');
		await expect(page).toHaveURL(/\/documents$/);
		const search = page.getByRole('searchbox');
		await expect(search).toBeFocused();
		await page.keyboard.type('g s');
		await expect(page).toHaveURL(/\/documents/);
	});
});

test.describe('flows with the keyboard alone', () => {
	test.use({ storageState: library.storageState });

	test('finds a document, moves through the grid and reads it', async ({ page }) => {
		await open(page, documentsScreen);
		await page.locator('h1').focus();
		await page.keyboard.press('/');
		await page.keyboard.type('Cubas');
		await expect(page.locator('a[data-document]')).toHaveCount(1);
		await page.keyboard.press('Tab');
		await page.keyboard.press('Tab');
		const card = page.locator('a[data-document]').first();
		await expect(card).toBeFocused();
		await expect(card).toHaveAttribute('aria-keyshortcuts', 'r');
		await page.keyboard.press('r');
		await expect(page).toHaveURL(new RegExp(`/documents/${created().secondDocumentId}/read`));
		await expect(page.frameLocator('#book').locator('h1')).toHaveText('I. Óbito do autor');
	});

	test('moves the grid by arrows, Home and End, with one tab stop', async ({ page }) => {
		await open(page, documentsScreen);
		const cards = page.locator('a[data-document]');
		await expect(cards).not.toHaveCount(0);
		await cards.first().focus();
		await expect(page.locator('a[data-document][tabindex="0"]')).toHaveCount(1);
		await page.keyboard.press('ArrowRight');
		await expect(cards.nth(1)).toBeFocused();
		await expect(page.locator('a[data-document][tabindex="0"]')).toHaveCount(1);
		await page.keyboard.press('Home');
		await expect(cards.first()).toBeFocused();
		await page.keyboard.press('End');
		await expect(cards.last()).toBeFocused();
		await page.keyboard.press('Tab');
		await expect(page.locator('a[data-document]:focus')).toHaveCount(0);
	});

	test('uploads a document', async ({ page }) => {
		await open(page, documentsScreen);
		const upload = page.getByRole('button', { name: en.upload });
		await upload.focus();
		const chooser = page.waitForEvent('filechooser');
		await page.keyboard.press('Enter');
		await (
			await chooser
		).setFiles(new URL('fixtures/memorias-postumas.epub', import.meta.url).pathname);
		await expect(page.locator('a[data-document]').first()).toBeVisible();
	});

	test('reads: turns pages and chapters, opens and closes the contents', async ({ page }) => {
		await open(page, screens.reader);
		const book = page.frameLocator('#book');
		await expect(book.locator('h1')).toBeVisible();
		await page.locator('#book').focus();
		await page.keyboard.press('[');
		await expect(book.locator('h1')).toHaveText('I. Do título');
		await page.keyboard.press(']');
		await expect(book.locator('h1')).toHaveText('II. Do livro');
		await page.keyboard.press('[');
		await expect(book.locator('h1')).toHaveText('I. Do título');

		const contents = page.getByRole('button', { name: en.reader_contents });
		await expect(contents).toHaveAttribute('aria-keyshortcuts', 't');
		await contents.focus();
		await page.keyboard.press('Enter');
		await expect(page.getByRole('dialog', { name: en.reader_contents })).toBeVisible();
		await page.keyboard.press('Escape');
		await expect(contents).toBeFocused();
	});

	test('rates a document as a radio group', async ({ page }) => {
		await open(page, documentScreen);
		const group = page.getByRole('radiogroup', { name: en.rating });
		const first = group.getByRole('radio').first();
		await first.focus();
		await expect(group.locator('[tabindex="0"]')).toHaveCount(1);
		await page.keyboard.press('ArrowRight');
		await page.keyboard.press('ArrowRight');
		const chosen = group.getByRole('radio', { checked: true });
		await expect(chosen).toBeFocused();
		await expect(chosen).toHaveAccessibleName(en.rating_stars.replace('{stars}', '1.5'));
	});

	test('the profile chooser lets the keyboard leave', async ({ page }) => {
		await page.addInitScript(() => localStorage.removeItem('lum.reader.profile'));
		await page.goto(screens.reader.path(created())!);
		const dialog = page.getByRole('dialog');
		await expect(dialog).toBeVisible();
		const back = dialog.getByRole('link', { name: en.reader_back });
		await back.focus();
		await page.keyboard.press('Enter');
		await expect(page).toHaveURL(new RegExp(`/documents/${created().documentId}$`));
	});

	test('the profile form keeps colors, typeface and size up front, and every setting in advanced', async ({
		page
	}) => {
		await page.addInitScript(() => localStorage.removeItem('lum.reader.profile'));
		await page.goto(screens.reader.path(created())!);
		const dialog = page.getByRole('dialog');
		await dialog.getByRole('button', { name: en.reader_new_profile }).click();
		const simple = dialog.getByRole('tabpanel');
		await expect(simple.getByRole('combobox', { name: en.reader_typeface })).toBeVisible();
		await expect(simple.getByRole('spinbutton', { name: en.reader_font_size })).toBeVisible();
		await expect(simple.getByText(en.reader_columns, { exact: true })).toHaveCount(0);
		await expect(simple.getByRole('spinbutton', { name: en.reader_line_height })).toHaveCount(0);
		await expect(simple.getByRole('combobox', { name: en.reader_text_align })).toHaveCount(0);

		await dialog.getByRole('tab', { name: en.reader_profile_advanced }).click();
		const advanced = dialog.getByRole('tabpanel');
		await expect(advanced.getByRole('combobox', { name: en.reader_typeface })).toBeVisible();
		await expect(advanced.getByText(en.reader_columns, { exact: true })).toBeVisible();
		await expect(advanced.getByRole('spinbutton', { name: en.reader_line_height })).toBeVisible();
		await expect(advanced.getByRole('combobox', { name: en.reader_text_align })).toBeVisible();
	});
});

test.describe('the user’s own keys', () => {
	test.use({ storageState: library.readerState });

	test('remaps an action and turns single keys off', async ({ page }) => {
		await page.goto('/settings');
		await page.getByRole('button', { name: en.shortcuts_customize }).click();
		const change = page.getByRole('button', {
			name: en.shortcut_change_label.replace('{action}', en.shortcut_help)
		});
		await change.click();
		await page.keyboard.press('Alt+k');
		await expect(page.getByRole('row', { name: new RegExp(en.shortcut_help) })).toContainText(
			'Alt+K'
		);
		await page.keyboard.press('Escape');
		await expect(page.getByRole('dialog')).toHaveCount(0);
		await page.locator('h1').focus();
		await page.keyboard.press('Alt+k');
		await expect(page.getByRole('dialog', { name: en.shortcuts })).toBeVisible();
		await page.keyboard.press('Escape');

		await page.getByRole('button', { name: en.shortcuts_customize }).click();
		await page.getByRole('switch', { name: en.shortcuts_single_key }).click();
		await expect(page.getByRole('switch', { name: en.shortcuts_single_key })).not.toBeChecked();
		await page.keyboard.press('Escape');
		await expect(page.getByRole('dialog')).toHaveCount(0);
		await page.locator('h1').focus();
		await page.keyboard.press('g');
		await page.keyboard.press('d');
		await expect(page).toHaveURL(/\/settings$/);
		await page.keyboard.press('Alt+k');
		await expect(page.getByRole('dialog', { name: en.shortcuts })).toBeVisible();
	});
});
