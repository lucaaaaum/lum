import {
	axeViolations,
	created,
	en,
	expect,
	library,
	open,
	screens,
	settled,
	test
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
