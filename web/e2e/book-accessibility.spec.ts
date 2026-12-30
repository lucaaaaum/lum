import { created, en, expect, library, open, screens, test } from './library.js';

test.use({ storageState: library.storageState });

test('the document screen says how its edition can be read', async ({ page }) => {
	await open(
		page,
		screens.signedIn.find(({ name }) => name === 'document')!
	);
	await page.getByRole('button', { name: en.a11y_title }).click();
	const section = page.getByRole('dialog', { name: en.a11y_title });
	await expect(section.getByRole('heading', { name: en.a11y_ways_of_reading })).toBeVisible();
	await expect(section).toContainText(en.a11y_nonvisual_readable);
	await expect(section).toContainText(en.a11y_conformance_accepted);
	await expect(section).toContainText(en.a11y_navigation_toc);
	await expect(section).toContainText(en.a11y_hazards_none);
	await expect(section).toContainText('Texto com títulos e sumário navegável.');
});

test('a book whose file says nothing shows that nothing is known', async ({ page }) => {
	// Both sample books describe their accessibility, so the answer is
	// stripped of it, as it comes for a file that says nothing.
	await page.route(`**/api/v1/documents/${created().documentId}`, async (route) => {
		const response = await route.fetch();
		const body = await response.json();
		delete body.manifestation.accessibility;
		await route.fulfill({ response, json: body });
	});
	await page.goto(`/documents/${created().documentId}`);
	await page.getByRole('button', { name: en.a11y_title }).click();
	const section = page.getByRole('dialog', { name: en.a11y_title });
	await expect(section).toContainText(en.a11y_nonvisual_unknown);
	await expect(section).toContainText(en.a11y_conformance_unknown);
	await expect(section.getByRole('heading')).toHaveText([
		en.a11y_title,
		en.a11y_ways_of_reading,
		en.a11y_conformance
	]);
});

test('documents are filtered by how they can be read and by hazards', async ({ page }) => {
	await page.goto('/documents?reading=without_sight&hazards=none');
	await expect(page.getByRole('link', { name: 'Dom Casmurro', exact: true })).toBeVisible();
	await expect(
		page.getByRole('list', { name: en.filters_active }).getByText(en.filter_reading_without_sight)
	).toBeVisible();
	await page.goto('/documents?reading=audio');
	await expect(page.locator('a[data-document]')).toHaveCount(0);
});

test('documents are left out by how they can be read', async ({ page }) => {
	await page.goto('/documents?not_reading=without_sight');
	await expect(
		page
			.getByRole('list', { name: en.filters_active })
			.getByText(en.filter_except.replace('{filter}', en.filter_reading_without_sight))
	).toBeVisible();
	await expect(page.getByRole('link', { name: 'Dom Casmurro', exact: true })).toHaveCount(0);
});
