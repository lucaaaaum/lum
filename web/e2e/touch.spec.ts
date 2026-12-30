import { devices } from '@playwright/test';
import { created, en, expect, library, open, screens, settled, test } from './library.js';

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

	// Android enlarges the interface with the system's text, which many phones
	// have large; the widest messages, in Portuguese, must still fit.
	for (const scale of [1, 1.3]) {
		test(`no screen is wider than a phone with its text at ${scale * 100}% @touch`, async ({
			browser,
			baseURL
		}) => {
			test.slow();
			const wide: string[] = [];
			for (const [storageState, shown] of [
				[library.storageState, [...screens.signedIn, screens.reader]],
				[undefined, screens.signedOut]
			] as const) {
				const context = await browser.newContext({
					...devices['Galaxy S24'],
					baseURL,
					storageState,
					locale: 'pt-BR'
				});
				const page = await context.newPage();
				const devtools = await context.newCDPSession(page);
				await devtools.send('Emulation.setEmulatedOSTextScale', { scale });
				for (const screen of shown) {
					const path = screen.path(created());
					if (!path) {
						continue;
					}
					await page.goto(path);
					await settled(page);
					const outside = await page
						.locator('h1, h2, button, input, select, a[data-slot="button"], [data-slot="nav-link"]')
						.evaluateAll((elements) =>
							elements
								.filter((element) => element.checkVisibility() && !element.closest('.sr-only'))
								.filter((element) => {
									const { left, right } = element.getBoundingClientRect();
									return left < -1 || right > window.screen.width + 1;
								})
								.map((element) => element.outerHTML.slice(0, 80))
						);
					wide.push(...outside.map((element) => `${screen.name}: ${element}`));
				}
				await context.close();
			}
			expect(wide).toEqual([]);
		});
	}

	test('each tap on the side of a page turns it, and one in the middle hides the bars @touch', async ({
		page
	}) => {
		await page.goto(`/documents/${created().documentId}/read?unit=c2&at=0`);
		await settled(page);
		const frame = page.frameLocator('iframe');
		await expect(frame.locator('p').first()).toBeVisible();
		// A phone's text large enough for the short chapter to take several pages.
		await page.setViewportSize({ width: 320, height: 360 });
		const pageShown = () =>
			frame
				.locator('html')
				.evaluate((root) => Math.round(root.scrollLeft / document.documentElement.clientWidth));
		await expect.poll(pageShown).toBe(0);
		const book = (await page.locator('iframe').boundingBox())!;
		const tap = (across: number) =>
			page.touchscreen.tap(book.x + book.width * across, book.y + book.height / 2);
		for (const turned of [1, 2]) {
			await tap(0.9);
			await expect.poll(pageShown).toBe(turned);
			// The caret a tap leaves behind comes after the turn.
			await page.waitForTimeout(400);
			expect(await pageShown()).toBe(turned);
		}

		const bars = page.locator('[data-slot="reader-bar"]');
		await tap(0.5);
		await expect(bars.first()).toBeHidden();
		await expect(bars.last()).toBeHidden();
		await tap(0.5);
		await expect(bars.first()).toBeVisible();
	});

	test('a radio button stays small and answers in the area around it @touch', async ({ page }) => {
		await page.goto('/shelves');
		await page.getByRole('main').getByRole('button').first().click();
		const radios = page.getByRole('radio');
		await expect(radios.first()).toBeVisible();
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

	test('going back while a book is still coming returns to the shelf @touch', async ({ page }) => {
		await open(
			page,
			screens.signedIn.find(({ name }) => name === 'documents')!
		);
		const title = page.locator('[data-slot="document-title"]').first();
		// Once seen, the book opens at once, and only its movement is waited for.
		await title.tap();
		await expect(page).toHaveURL(/documents\/[^/]+$/);
		await expect(title).toHaveCount(0);
		await page.goBack();
		await expect(title).toBeVisible();

		// A slow phone takes a while to draw the shelf the book leaves, and the
		// user goes back within it.
		await page.evaluate(() => {
			document.startViewTransition = ((change: () => Promise<void>) => {
				document.startViewTransition = undefined!;
				history.back();
				const finished = new Promise((resolve) => setTimeout(resolve, 500)).then(change);
				finished.finally(() => (document.documentElement.dataset.wentBack = ''));
				return { finished };
			}) as typeof document.startViewTransition;
		});
		await title.tap();
		await expect(page.locator('html[data-went-back]')).toBeAttached();
		await settled(page);
		await expect(page).toHaveURL(/\/documents$/);
		await expect(title).toBeVisible();
	});
});
