import type { Page } from '@playwright/test';
import { axeViolations, created, en, expect, library, settled, test } from './library.js';

const work = {
	source: 'openlibrary',
	id: 'OL1W',
	kind: 'work',
	title: 'Dom Casmurro',
	authors: ['Machado de Assis'],
	date: '1899',
	edition_count: 12,
	url: 'https://openlibrary.org/works/OL1W'
};
const edition = {
	source: 'openlibrary',
	id: 'OL1M',
	kind: 'edition',
	title: 'Dom Casmurro',
	publisher: 'Garnier',
	date: '1900',
	languages: ['pt'],
	isbn: '9780000000002',
	url: 'https://openlibrary.org/books/OL1M'
};

/**
 * Answers for lum what depends on an external catalog, since the tests run
 * offline, with every source off: that the user may identify the document,
 * and what the catalog holds.
 */
async function withACatalog(page: Page, { cataloged }: { cataloged: boolean }) {
	const asked: { searches: URL[]; chosen: unknown[] } = { searches: [], chosen: [] };
	const document = `**/api/v1/documents/${created().documentId}`;
	let identified = false;
	await page.route(document, async (route) => {
		const response = await route.fetch();
		const body = await response.json();
		body.can_identify = true;
		if (identified) {
			body.manifestation = { ...body.manifestation, title: 'Dom Casmurro (Garnier)' };
		} else if (!cataloged) {
			delete body.manifestation;
		}
		await route.fulfill({ response, json: body });
	});
	await page.route(`${document}/identification/candidates?*`, async (route) => {
		asked.searches.push(new URL(route.request().url()));
		const nothing = asked.searches.at(-1)!.searchParams.get('q') === 'nothing';
		await route.fulfill({
			json: nothing ? { total_count: 0, items: [] } : { total_count: 11, items: [work] }
		});
	});
	await page.route(`${document}/identification/works/OL1W/editions?*`, (route) =>
		route.fulfill({ json: { total_count: 1, items: [edition] } })
	);
	await page.route(`${document}/identification`, async (route) => {
		asked.chosen.push(route.request().postDataJSON());
		identified = true;
		const response = await page.request.get(route.request().url().replace('/identification', ''), {
			headers: { authorization: route.request().headers().authorization }
		});
		const body = await response.json();
		body.can_identify = true;
		body.manifestation = { ...body.manifestation, title: 'Dom Casmurro (Garnier)' };
		await route.fulfill({ json: body });
	});
	await page.goto(`/documents/${created().documentId}`);
	await settled(page);
	return asked;
}

test.describe('identifying a book by hand', () => {
	test.use({ storageState: library.storageState });

	test('corrects one lum identified, from the work to its edition @axe', async ({ page }) => {
		const asked = await withACatalog(page, { cataloged: true });
		await page.getByRole('tab', { name: en.document_details }).click();
		await page.getByRole('button', { name: en.identify }).click();
		const dialog = page.getByRole('dialog');
		await expect(dialog.getByLabel(en.identify_search)).toHaveValue(/Dom Casmurro.*Machado/);
		expect(asked.searches, 'nothing leaves the server before the user asks').toHaveLength(0);

		await dialog.getByRole('button', { name: en.search, exact: true }).click();
		const found = dialog.getByRole('list', { name: en.identify_results });
		await expect(found.getByRole('listitem')).toHaveCount(1);
		expect(await axeViolations(page)).toEqual([]);
		await dialog.getByRole('button', { name: en.next }).click();
		await expect.poll(() => asked.searches.at(-1)?.searchParams.get('offset')).toBe('10');

		await found.getByRole('button', { name: /Dom Casmurro/ }).click();
		await expect(dialog.getByRole('heading', { level: 3 })).toBeFocused();
		await dialog.getByRole('button', { name: en.identify_back }).click();
		await expect(found.getByRole('button', { name: /Dom Casmurro/ })).toBeFocused();
		await found.getByRole('button', { name: /Dom Casmurro/ }).click();
		await expect(dialog.getByText('ISBN 9780000000002')).toBeVisible();
		expect(await axeViolations(page)).toEqual([]);

		await dialog.getByRole('button', { name: /Garnier/ }).click();
		await expect(dialog).toHaveCount(0);
		await expect(page.getByRole('heading', { level: 1 })).toHaveText('Dom Casmurro (Garnier)');
		await expect(page.getByRole('heading', { level: 1 })).toBeFocused();
		expect(asked.chosen).toEqual([{ source: 'openlibrary', id: 'OL1M' }]);
	});

	test('names one lum could not identify, whatever its edition @axe', async ({ page }) => {
		const asked = await withACatalog(page, { cataloged: false });
		await expect(page.getByText(en.identify_unknown, { exact: true })).toBeVisible();
		expect(await axeViolations(page)).toEqual([]);
		await page.getByRole('button', { name: en.identify }).click();
		const dialog = page.getByRole('dialog');

		await dialog.getByLabel(en.identify_search).fill('nothing');
		await page.keyboard.press('Enter');
		await expect(dialog.getByText(en.identify_nothing)).toBeVisible();

		await dialog.getByLabel(en.identify_search).fill('dom casmurro');
		await page.keyboard.press('Enter');
		await dialog
			.getByRole('list', { name: en.identify_results })
			.getByRole('button', { name: /Dom Casmurro/ })
			.click();
		await dialog.getByRole('button', { name: en.identify_any_edition }).click();
		await expect(page.getByRole('heading', { level: 1 })).toBeFocused();
		await expect(page.getByText(en.identify_unknown, { exact: true })).toHaveCount(0);
		expect(asked.chosen).toEqual([{ source: 'openlibrary', id: 'OL1W' }]);
	});

	test('fits a phone', async ({ page }) => {
		await page.setViewportSize({ width: 320, height: 568 });
		await withACatalog(page, { cataloged: true });
		await page.getByRole('tab', { name: en.document_details }).click();
		await page.getByRole('button', { name: en.identify }).click();
		const dialog = page.getByRole('dialog');
		await dialog.getByRole('button', { name: en.search, exact: true }).click();
		await dialog
			.getByRole('button', { name: /Dom Casmurro/ })
			.first()
			.click();
		await expect(dialog.getByRole('button', { name: /Garnier/ })).toBeInViewport();
		const box = (await dialog.boundingBox())!;
		expect(box.x).toBeGreaterThanOrEqual(0);
		expect(box.x + box.width).toBeLessThanOrEqual(320);
	});
});

test('identifying is offered only to who may', async ({ browser }) => {
	const context = await browser.newContext({ storageState: library.storageState });
	const page = await context.newPage();
	await page.goto(`/documents/${created().documentId}`);
	await settled(page);
	await page.getByRole('tab', { name: en.document_details }).click();
	await expect(page.getByRole('button', { name: en.identify })).toHaveCount(0);
	await context.close();
});
