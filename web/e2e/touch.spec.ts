import { en, expect, library, open, screens, test } from './library.js';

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

	test('a radio button stays small and answers in the area around it @touch', async ({ page }) => {
		await page.goto('/documents');
		await page
			.getByRole('banner')
			.getByRole('button', { name: /light|dark|device/i })
			.click();
		const radios = page.getByRole('radio');
		await expect(radios).toHaveCount(3);
		const sizes = await radios.evaluateAll((elements) =>
			elements.map((element) => {
				const area = getComputedStyle(element, '::after');
				return {
					drawn: element.getBoundingClientRect().height,
					area: Math.min(parseFloat(area.width), parseFloat(area.height))
				};
			})
		);
		for (const { drawn, area } of sizes) {
			expect(drawn).toBeLessThanOrEqual(20);
			expect(area).toBeGreaterThanOrEqual(43.5);
		}
	});

	test('the navigation stays at the foot of the screen, on one line @touch', async ({ page }) => {
		await page.goto('/documents');
		await expect(page.locator('h1')).toBeVisible();
		await page.setViewportSize({ width: 320, height: 640 });
		const links = page.getByRole('navigation').getByRole('link');
		const boxes = await links.evaluateAll((elements) =>
			elements.map((element) => element.getBoundingClientRect().toJSON())
		);
		expect(new Set(boxes.map(({ top }) => Math.round(top))).size).toBe(1);
		expect(boxes[0].bottom).toBeGreaterThan(560);
		expect(boxes.at(-1)!.right).toBeLessThanOrEqual(320);
		await page.evaluate(() => scrollTo(0, document.body.scrollHeight));
		await expect(links.first()).toBeInViewport({ ratio: 1 });

		// A window as short as a page zoomed to 400% leaves the navigation in the page.
		await page.setViewportSize({ width: 320, height: 256 });
		await expect(links.first()).not.toBeInViewport();
	});

	test('the bar that saves settings shows once there is something to save @touch', async ({
		page
	}) => {
		await page.goto('/settings');
		await expect(page.locator('h1')).toBeVisible();
		const save = page.getByRole('button', { name: en.save, exact: true });
		await expect(page.getByRole('switch').first()).toBeAttached();
		await expect(save).toBeHidden();
		await page.locator('#resume-abandoned-readings').click();
		await expect(save).toBeInViewport({ ratio: 1 });
		const navigation = (await page.getByRole('navigation').boundingBox())!;
		const button = (await save.boundingBox())!;
		expect(button.y + button.height).toBeLessThanOrEqual(navigation.y);
	});
});
