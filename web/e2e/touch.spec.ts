import { expect, library, open, screens, test } from './library.js';

const controls =
	'button, select, input:not([type="hidden"], [type="checkbox"], [type="radio"]), [role="button"], [role="tab"], a[data-slot="button"], nav a';

test.describe('on a touch screen', () => {
	test.use({ storageState: library.storageState });

	for (const screen of [...screens.signedIn, screens.reader]) {
		test(`${screen.name} has controls of 44 by 44 CSS pixels @touch`, async ({ page }) => {
			await open(page, screen);
			const small = await page.locator(controls).evaluateAll((elements) =>
				elements
					.filter((element) => element.checkVisibility())
					.map((element) => {
						// A switch answers in the area around it, larger than what it draws.
						const area = getComputedStyle(element, '::after');
						return element.matches('[role="switch"]')
							? { element, box: { width: parseFloat(area.width), height: parseFloat(area.height) } }
							: { element, box: element.getBoundingClientRect() };
					})
					.filter(({ box }) => box.width > 0 && (box.width < 43.5 || box.height < 43.5))
					.map(
						({ element, box }) =>
							`${element.outerHTML.slice(0, 100)}: ${box.width.toFixed(1)}×${box.height.toFixed(1)}`
					)
			);
			expect(small).toEqual([]);
		});
	}
});
