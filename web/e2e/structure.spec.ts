import type { Page } from '@playwright/test';
import { controlBoundaries, focusOutline } from './contrast.js';
import { expect, library, open, screens, test, type Screen } from './library.js';

/** Every screen has the landmarks, one heading, a matching title and a way past the header. */
async function checkStructure(page: Page) {
	const heading = page.locator('h1');
	await expect(heading).toHaveCount(1);
	await expect(page.getByRole('banner')).toHaveCount(1);
	await expect(page.getByRole('main')).toHaveCount(1);
	const title = await page.title();
	expect(title.startsWith((await heading.innerText()).trim())).toBe(true);
	expect(await page.evaluate(() => document.documentElement.lang)).toMatch(/^(en|pt-BR)$/);
	await expect(page.locator('[aria-live="polite"]').first()).toBeAttached();
	await expect(page.locator('[aria-live="assertive"]').first()).toBeAttached();
	await expect(
		page.locator('svg:not([aria-hidden="true"], [aria-label], [aria-labelledby], [role="img"])')
	).toHaveCount(0);

	await page.keyboard.press('Tab');
	const skip = page.locator(':focus');
	await expect(skip).toHaveAttribute('href', '#content');
	await expect(skip).toBeVisible();
	await page.keyboard.press('Enter');
	await expect(page.locator(':focus')).toHaveAttribute('id', 'content');
}

/** The interface fits 320 CSS pixels, what 400% zoom leaves of a 1280-pixel screen. */
async function checkReflow(page: Page) {
	await page.setViewportSize({ width: 320, height: 256 });
	await page.waitForTimeout(100);
	const overflow = await page.evaluate(
		() => document.documentElement.scrollWidth - document.documentElement.clientWidth
	);
	expect(overflow).toBeLessThanOrEqual(0);
}

/** Every control the keyboard reaches shows a solid outline of 2 CSS pixels or more. */
async function checkFocus(page: Page, stops = 25) {
	await page.locator('body').focus();
	for (let i = 0; i < stops; i++) {
		await page.keyboard.press('Tab');
		const outline = await page.evaluate(() => {
			const element = document.activeElement as HTMLElement | null;
			if (!element || element === document.body || element.tagName === 'IFRAME') {
				return null;
			}
			const style = getComputedStyle(element);
			return {
				element: element.outerHTML.slice(0, 120),
				style: style.outlineStyle,
				width: parseFloat(style.outlineWidth)
			};
		});
		if (outline) {
			expect(outline, outline.element).toMatchObject({ style: 'solid' });
			expect(outline.width, outline.element).toBeGreaterThanOrEqual(2);
			const shown = await focusOutline(page);
			expect(shown?.contrast, shown?.element).toBeGreaterThanOrEqual(3);
		}
	}
}

function forEachScreen(list: Screen[]) {
	for (const screen of list) {
		test(`${screen.name} has form controls whose boundaries contrast 3:1 @theme`, async ({
			page
		}) => {
			await open(page, screen);
			const faint = (await controlBoundaries(page)).filter(({ contrast }) => contrast < 3);
			expect(faint).toEqual([]);
		});
		test(`${screen.name} has landmarks, a heading, a title and a skip link`, async ({ page }) => {
			await open(page, screen);
			await checkStructure(page);
		});
		test(`${screen.name} fits 320 CSS pixels`, async ({ page }) => {
			await open(page, screen);
			await checkReflow(page);
		});
		test(`${screen.name} shows focus on every control @theme`, async ({ page }) => {
			await open(page, screen);
			await checkFocus(page);
		});
	}
}

test.describe('signed out', () => {
	forEachScreen(screens.signedOut);
});

test.describe('signed in', () => {
	test.use({ storageState: library.storageState });
	forEachScreen(screens.signedIn);

	test('a new screen moves focus to its heading', async ({ page }) => {
		await page.goto('/documents');
		await expect(page.locator('h1')).toBeVisible();
		await page
			.getByRole('navigation')
			.getByRole('link', { name: /shelves|estantes/i })
			.click();
		await expect(page.locator('h1')).toBeFocused();
	});

	test('the reader skips to the book', async ({ page }) => {
		await open(page, screens.reader);
		await page.keyboard.press('Tab');
		await expect(page.locator(':focus')).toHaveAttribute('href', '#content');
		await page.keyboard.press('Tab');
		const skip = page.locator(':focus');
		await expect(skip).toHaveAttribute('href', '#book');
		await page.keyboard.press('Enter');
		await expect(page.locator('#book')).toBeFocused();
	});
});
