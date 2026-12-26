import type { Page } from '@playwright/test';
import { created, expect, library, screens, settled, test } from './library.js';

type Box = { name: string; left: number; right: number; top: number; bottom: number };

/** Where every control stands on the page; links within a text flow with it, and are left out. */
function controls(page: Page): Promise<Box[]> {
	return page.evaluate(() => {
		const seen: Record<string, number> = {};
		return (
			[
				...document.querySelectorAll<HTMLElement>(
					'button, input, [role="tab"], [data-slot="button"], [data-slot="nav-link"]'
				)
			]
				// The owner's note hangs a little askew where a theme draws it on paper.
				.filter(
					(control) => control.checkVisibility() && !control.closest('[data-slot="owner-note"]')
				)
				.map((control) => {
					const box = control.getBoundingClientRect();
					const label = (control.getAttribute('aria-label') ?? control.innerText ?? '').trim();
					seen[label] = (seen[label] ?? 0) + 1;
					return {
						name: `${label} ${seen[label]}`,
						left: box.left,
						right: box.right,
						top: box.top + scrollY,
						bottom: box.bottom + scrollY
					};
				})
		);
	});
}

/** The controls more than a pixel and a half from where they were, what a rounding may take. */
function movedFrom(before: Box[], after: Box[]): Box[] {
	return after.filter(
		(control, i) =>
			control.name !== before[i]?.name ||
			(['left', 'right', 'top', 'bottom'] as const).some(
				(side) => Math.abs(control[side] - before[i][side]) > 1.5
			)
	);
}

const reading = {
	status: 'reading',
	visibility: 'private',
	last_read_at: '1899-12-25T12:00:00Z',
	position: { unit_id: 'c1', progression: 0.5, total_progression: 0.14 }
};

const readThrough = {
	id: '00000000-0000-7000-8000-000000000001',
	started_on: '1899-12-01',
	finished_on: '1900-01-05'
};

test.describe('the theme moves no control (R21)', () => {
	test.use({ storageState: library.storageState, reducedMotion: 'reduce' });

	for (const width of [1280, 390]) {
		for (const screen of screens.signedIn) {
			test(`on the ${screen.name} screen, ${width} pixels wide`, async ({ page }) => {
				await page.setViewportSize({ width, height: 900 });
				// Tests that read the same book meanwhile would stamp another date and
				// move its place.
				await page.route('**/documents/*/reading', (route) => route.fulfill({ json: reading }));
				await page.route('**/reading/read-throughs?*', (route) =>
					route.fulfill({ json: { total_count: 1, items: [readThrough] } })
				);
				await page.goto(screen.path(created())!);
				await settled(page);
				// The attribute alone, so what the screen says is the same in every theme.
				const wear = (theme: string) =>
					page.evaluate((theme) => {
						document.documentElement.dataset.theme = theme;
					}, theme);
				await wear('plain');
				await page.evaluate(() => document.fonts.ready);
				const plain = await controls(page);
				expect(plain.length).toBeGreaterThan(5);
				for (const theme of ['paper', 'desk', 'cabinet']) {
					await wear(theme);
					// The theme's typefaces take a moment to load, and the text settles with them.
					await expect
						.poll(async () => movedFrom(plain, await controls(page)), {
							message: `the ${theme} theme`
						})
						.toEqual([]);
				}
			});
		}
	}
});
