import type { APIRequestContext, Page } from '@playwright/test';
import {
	axeViolations,
	created,
	en,
	expect,
	library,
	open,
	screens,
	settled,
	test,
	tokenIn
} from './library.js';

const documentScreen = screens.signedIn.find((screen) => screen.name === 'document')!;

test.describe("a document's record", () => {
	test.use({ storageState: library.storageState });

	test('cuts a long summary until asked for the rest, and says where it came from', async ({
		page
	}) => {
		await open(page, documentScreen);
		const summary = page.getByRole('region', { name: en.summary });
		await expect(summary).toContainText(en.summary_source_file);
		await expect(summary).not.toContainText('<p>');
		const text = summary.locator('p');
		const short = (await text.boundingBox())!.height;
		await summary.getByRole('button', { name: en.read_more }).click();
		expect((await text.boundingBox())!.height).toBeGreaterThan(short);
		await summary.getByRole('button', { name: en.read_less }).click();
		expect((await text.boundingBox())!.height).toBe(short);
	});

	test("shows a long owner's note whole in a dialog", async ({ page }) => {
		await open(page, documentScreen);
		const note = page.getByRole('complementary', { name: en.owner_note });
		await note.getByRole('button', { name: en.read_whole_note }).click();
		await expect(page.getByRole('dialog')).toContainText('Falta a página 35');
		expect(await axeViolations(page)).toEqual([]);
		await page.keyboard.press('Escape');
		await expect(note.getByRole('button', { name: en.read_whole_note })).toBeFocused();
	});

	test('lets the owner add a note from the settings, change it and take it back', async ({
		page
	}) => {
		await page.goto(`/documents/${created().secondDocumentId}`);
		await settled(page);
		const note = page.getByRole('complementary', { name: en.owner_note });
		await expect(note).toHaveCount(0);

		await page.getByRole('tab', { name: en.settings }).click();
		await page.getByRole('button', { name: en.owner_note_add }).click();
		await page.getByLabel(en.owner_note_text, { exact: true }).fill('Falta a capa.');
		expect(await axeViolations(page)).toEqual([]);
		await page.getByRole('dialog').getByRole('button', { name: en.save }).click();
		await expect(note).toContainText('Falta a capa.');

		await note.getByRole('button', { name: en.owner_note_edit }).click();
		await page.getByLabel(en.owner_note_text, { exact: true }).fill('');
		await page.getByRole('dialog').getByRole('button', { name: en.save }).click();
		await expect(note).toHaveCount(0);
	});
});

test("only the owner may change a document's note", async ({ browser }) => {
	const context = await browser.newContext({ storageState: library.readerState });
	const page = await context.newPage();
	await open(page, documentScreen);
	const note = page.getByRole('complementary', { name: en.owner_note });
	await expect(note).toContainText('Falta a página 35');
	await expect(note.getByRole('button', { name: en.owner_note_edit })).toHaveCount(0);
	await context.close();
});

test.describe('the dates of a reading', () => {
	// They change the same reading, one after the other.
	test.describe.configure({ mode: 'serial' });
	test.use({ storageState: library.readerState });

	const reading = () => `/api/v1/documents/${created().documentId}/reading`;
	const headers = () => ({ Authorization: `Bearer ${tokenIn(library.readerState)}` });

	/** The record of a book the reader has never opened, as far as lum knows. */
	async function openUnread(page: Page, request: APIRequestContext) {
		const dates = await request.get(`${reading()}/read-throughs`, { headers: headers() });
		for (const { id } of (await dates.json()).items) {
			await request.delete(`${reading()}/read-throughs/${id}`, { headers: headers() });
		}
		await request.patch(reading(), {
			headers: headers(),
			data: { undo: true, clear: ['status'] }
		});
		// Another test chooses this reader's motion meanwhile.
		await page.route('**/api/v1/users/me/settings', async (route) => {
			const response = await route.fetch();
			await route.fulfill({ response, json: { ...(await response.json()), motion: 'system' } });
		});
		await open(page, documentScreen);
		return page.getByRole('table', { name: en.reading_dates });
	}

	const status = (page: Page, name: string) => page.getByRole('button', { name, exact: true });

	test('are stamped as the status changes, taken back and corrected', async ({ page, request }) => {
		const slip = await openUnread(page, request);
		const stamps = slip.getByRole('button', { name: /change$/ });
		await expect(stamps).toHaveCount(0);

		await status(page, en.reading_status_reading).click();
		await expect(stamps).toHaveCount(1);
		await expect(slip.locator('[data-fresh] [data-slot="stamp"]')).toHaveCSS(
			'animation-name',
			'stamp-falls'
		);
		await status(page, en.reading_status_read).click();
		await expect(stamps).toHaveCount(2);

		await status(page, en.reading_status_read).click();
		await expect(stamps).toHaveCount(1);
		await expect(status(page, en.reading_status_reading)).toHaveAttribute('aria-pressed', 'true');

		await status(page, en.reading_status_read).click();
		await expect(stamps).toHaveCount(2);
		await status(page, en.reading_status_reading).click();
		await expect(stamps).toHaveCount(3);

		await stamps.first().click();
		await slip.getByLabel(en.reading_started, { exact: true }).fill('1899-12-01');
		await page.keyboard.press('Enter');
		const corrected = slip.getByRole('button', { name: /Dec 1, 1899/ });
		await expect(corrected).toBeFocused();
		expect(await axeViolations(page)).toEqual([]);

		await corrected.press('Enter');
		await slip.getByLabel(en.reading_started, { exact: true }).fill('');
		await page.keyboard.press('Enter');
		await expect(stamps).toHaveCount(2);
		await expect(slip.getByRole('button', { name: en.add_start_date })).toBeVisible();
	});

	test('refuse an end before the beginning, and wait for one that makes sense', async ({
		page,
		request
	}) => {
		const slip = await openUnread(page, request);
		await status(page, en.reading_status_read).click();
		await slip.getByRole('button', { name: en.add_start_date }).click();
		const field = slip.getByLabel(en.reading_started, { exact: true });
		await field.fill('2999-01-01');
		await page.keyboard.press('Enter');
		await expect(page.getByText(en.reading_dates_refused)).toBeVisible();
		await page.keyboard.press('Escape');
		await expect(field).toHaveCount(0);
		await expect(page.getByText(en.reading_dates_refused)).toHaveCount(0);
	});

	test('appear without the stamp for a reader who asked for less motion', async ({
		page,
		request
	}) => {
		await page.emulateMedia({ reducedMotion: 'reduce' });
		const slip = await openUnread(page, request);
		await status(page, en.reading_status_read).click();
		await expect(slip.getByRole('button', { name: /change$/ })).toHaveCount(1);
		await expect(slip.locator('[data-slot="stamp"]')).toBeHidden();
	});
});
