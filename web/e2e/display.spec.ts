import type { Page } from '@playwright/test';
import {
	choose,
	chooseTheme,
	created,
	en,
	expect,
	library,
	open,
	screens,
	test,
	tokenIn
} from './library.js';
import { contrastOf } from './contrast.js';

/** The pairs of the interface's colors that WCAG holds to a contrast: text 4.5:1, boundaries and focus 3:1. */
const pairs: [string, string, number][] = [
	['--foreground', '--background', 4.5],
	['--card-foreground', '--card', 4.5],
	['--popover-foreground', '--popover', 4.5],
	['--primary-foreground', '--primary', 4.5],
	['--secondary-foreground', '--secondary', 4.5],
	['--accent-foreground', '--accent', 4.5],
	['--muted-foreground', '--background', 4.5],
	['--muted-foreground', '--card', 4.5],
	['--destructive', '--background', 4.5],
	['--input', '--background', 3],
	['--primary', '--background', 3],
	['--focus-ring', '--background', 3],
	['--focus-ring', '--card', 3],
	['--focus-ring', '--popover', 3],
	['--action-foreground', '--action', 4.5],
	['--action', '--background', 3]
];

/** What a theme draws beyond the shared colors: the paper's grooves, the desk's tabs and felt, the cabinet's leather band, and the themes' icon buttons. */
const ownPairs: Record<string, [string, string, number][]> = {
	paper: [
		['--muted-foreground', '--track', 4.5],
		['--foreground', '--track', 4.5],
		['--progress', '--track', 3],
		['--foreground', '--key', 4.5],
		['--foreground', '--key-hover', 4.5],
		['--foreground', '--key-pressed', 4.5]
	],
	desk: [
		['--foreground', '--desk', 4.5],
		['--muted-foreground', '--desk', 4.5],
		['--muted-foreground', '--tab', 4.5],
		['--focus-ring', '--desk', 3],
		['--focus-ring', '--tab', 3],
		['--foreground', '--key', 4.5],
		['--foreground', '--key-hover', 4.5],
		['--foreground', '--key-pressed', 4.5]
	],
	cabinet: [
		['--leather-foreground', '--leather', 4.5],
		['--leather-muted', '--leather', 4.5],
		['--gilt', '--leather', 4.5],
		['--key-foreground', '--key', 4.5],
		['--key-foreground', '--key-hover', 4.5],
		['--key-foreground', '--key-pressed', 4.5]
	],
	plain: []
};

for (const theme of ['paper', 'desk', 'cabinet', 'plain']) {
	for (const scheme of ['light', 'dark'] as const) {
		test(`the ${theme} theme's ${scheme} colors contrast as WCAG asks`, async ({ page }) => {
			await page.addInitScript((theme) => localStorage.setItem('lum.theme', theme), theme);
			await page.emulateMedia({ colorScheme: scheme });
			await page.goto('/login');
			await expect(page.locator('html')).toHaveAttribute('data-theme', theme);
			await expect(page.locator('html')).toHaveClass(scheme === 'dark' ? /dark/ : /^(?!.*dark)/);
			const found = await contrastOf(page, [...pairs, ...ownPairs[theme]]);
			expect(found.filter(({ contrast, minimum }) => contrast < minimum)).toEqual([]);
		});
	}
}

test.describe('theme', () => {
	// They change the theme of the same account, so one runs after the other.
	test.describe.configure({ mode: 'default' });
	test.use({ storageState: library.readerState });

	test('is paper until the user chooses, and is kept for the next load', async ({
		page,
		request
	}) => {
		const token = tokenIn(library.readerState);
		await request.patch('/api/v1/users/me/settings', {
			headers: { Authorization: `Bearer ${token}` },
			data: { theme: 'paper' }
		});
		await page.goto('/settings');
		await expect(page.locator('html')).toHaveAttribute('data-theme', 'paper');

		await chooseTheme(page, en.theme_desk);
		await page.getByRole('button', { name: en.save, exact: true }).click();
		await expect(page.locator('html')).toHaveAttribute('data-theme', 'desk');
		expect(await page.evaluate(() => localStorage.getItem('lum.theme'))).toBe('desk');

		await page.reload();
		await expect(page.locator('html')).toHaveAttribute('data-theme', 'desk');
		await chooseTheme(page, en.theme_paper);
		await page.getByRole('button', { name: en.save, exact: true }).click();
		await expect(page.locator('html')).toHaveAttribute('data-theme', 'paper');
	});

	test('changes from the bar at once, and leaves what the settings were changing', async ({
		page,
		request
	}) => {
		const headers = { Authorization: `Bearer ${tokenIn(library.readerState)}` };
		const saved = async () =>
			(await request.get('/api/v1/users/me/settings', { headers })).json() as Promise<
				Record<string, string>
			>;
		await request.patch('/api/v1/users/me/settings', {
			headers,
			data: { theme: 'paper', motion: 'system' }
		});
		await page.goto('/settings');
		await choose(page, en.motion, en.motion_reduce);

		await page.getByRole('button', { name: en.appearance }).click();
		await page.getByRole('button', { name: en.theme_cabinet }).click();
		await expect(page.locator('html')).toHaveAttribute('data-theme', 'cabinet');
		await expect.poll(async () => (await saved()).theme).toBe('cabinet');
		await page.keyboard.press('Escape');

		await page.getByRole('button', { name: en.save, exact: true }).click();
		await expect.poll(async () => (await saved()).motion).toBe('reduce');
		expect((await saved()).theme).toBe('cabinet');
		await expect(page.locator('html')).toHaveAttribute('data-theme', 'cabinet');
		await request.patch('/api/v1/users/me/settings', {
			headers,
			data: { theme: 'paper', motion: 'system' }
		});
	});

	test('is seen before it is chosen, whichever is in use', async ({ page }) => {
		const drawn = async (used: string) => {
			await page.goto('/login');
			await page.evaluate((theme) => localStorage.setItem('lum.theme', theme), used);
			await page.route('**/api/v1/users/me/settings', async (route) => {
				const response = await route.fetch();
				await route.fulfill({
					response,
					json: { ...(await response.json()), theme: used, color_scheme: 'light' }
				});
			});
			await page.goto('/documents');
			await expect(page.locator('html')).toHaveAttribute('data-theme', used);
			await page.getByRole('button', { name: en.appearance }).click();
			const looks = await page.locator('.theme-preview').evaluateAll((previews) =>
				previews.map((preview) => {
					const style = getComputedStyle(preview);
					return [
						style.backgroundColor,
						getComputedStyle(preview.querySelector('.preview-title')!).fontFamily,
						getComputedStyle(preview.querySelector('.preview-action')!).backgroundColor
					].join(' ');
				})
			);
			await page.unroute('**/api/v1/users/me/settings');
			return looks;
		};
		const fromPlain = await drawn('plain');
		expect(new Set(fromPlain).size).toBe(4);
		expect(await drawn('cabinet')).toEqual(fromPlain);
	});
});

test.describe('color scheme before signing in', () => {
	test.use({ storageState: { cookies: [], origins: [] } });

	for (const theme of ['paper', 'desk', 'cabinet', 'plain']) {
		test(`the choice holds in the ${theme} theme`, async ({ page }) => {
			await page.addInitScript((theme) => {
				localStorage.setItem('lum.theme', theme);
				localStorage.setItem('lum.color-scheme', 'light');
			}, theme);
			await page.emulateMedia({ colorScheme: 'dark' });
			await page.goto('/login');
			await expect(page.locator('html')).toHaveAttribute('data-theme', theme);
			await expect(page.locator('html')).not.toHaveClass(/dark/);
		});
	}
});

test.describe('color scheme', () => {
	test.use({ storageState: library.readerState });

	test('follows the device until the user chooses light or dark', async ({ page, request }) => {
		const token = tokenIn(library.readerState);
		await request.patch('/api/v1/users/me/settings', {
			headers: { Authorization: `Bearer ${token}` },
			data: { color_scheme: 'system' }
		});
		const html = page.locator('html');
		await page.emulateMedia({ colorScheme: 'dark' });
		await page.goto('/documents');
		await expect(html).toHaveClass(/dark/);

		await page.getByRole('button', { name: en.appearance }).click();
		await page.getByRole('button', { name: en.color_scheme_light, exact: true }).click();
		await expect(html).not.toHaveClass(/dark/);
		await expect
			.poll(async () => {
				const response = await request.get('/api/v1/users/me/settings', {
					headers: { Authorization: `Bearer ${token}` }
				});
				return (await response.json()).color_scheme;
			})
			.toBe('light');

		await page.emulateMedia({ colorScheme: 'light' });
		await page.goto('/settings');
		await choose(page, en.color_scheme, en.color_scheme_dark);
		await page.getByRole('button', { name: en.save, exact: true }).click();
		await expect(html).toHaveClass(/dark/);
		await page.reload();
		await expect(html).toHaveClass(/dark/);

		await choose(page, en.color_scheme, en.color_scheme_system);
		await page.getByRole('button', { name: en.save, exact: true }).click();
		await expect(html).not.toHaveClass(/dark/);
	});
});

test.describe('motion', () => {
	test.use({ storageState: library.readerState });

	test('follows the device until the user chooses, then the user', async ({ page, request }) => {
		const token = tokenIn(library.readerState);
		const settings = (motion: string) =>
			request.patch('/api/v1/users/me/settings', {
				headers: { Authorization: `Bearer ${token}` },
				data: { motion }
			});

		await settings('system');
		await page.emulateMedia({ reducedMotion: 'reduce' });
		await page.goto('/settings');
		await expect(page.locator('html')).toHaveAttribute('data-motion', 'reduce');
		await page.emulateMedia({ reducedMotion: 'no-preference' });
		await expect(page.locator('html')).toHaveAttribute('data-motion', 'full');

		await choose(page, en.motion, en.motion_reduce);
		await page.getByRole('button', { name: en.save, exact: true }).click();
		await expect(page.locator('html')).toHaveAttribute('data-motion', 'reduce');
		const transition = await page.evaluate(() => {
			const probe = document.createElement('div');
			probe.className = 'transition-all duration-500';
			document.body.append(probe);
			return getComputedStyle(probe).transitionDuration;
		});
		expect(transition).toBe('0.001s');

		await settings('full');
		await page.emulateMedia({ reducedMotion: 'reduce' });
		await page.reload();
		await expect(page.locator('html')).toHaveAttribute('data-motion', 'full');
	});
});

test.describe('forced colors', () => {
	test.use({ storageState: library.storageState });

	test('keep the boundaries and states of switches and selects, and focus', async ({ page }) => {
		await page.emulateMedia({ forcedColors: 'active' });
		await open(
			page,
			screens.signedIn.find((screen) => screen.name === 'settings')!
		);
		const marks = await page
			.locator('[data-slot="switch"], [data-slot="select-trigger"]')
			.evaluateAll((elements) =>
				elements.map((element) => {
					const style = getComputedStyle(element);
					return {
						border: style.borderTopStyle !== 'none' && parseFloat(style.borderTopWidth) >= 1,
						checked: element.getAttribute('data-state') === 'checked',
						fill: style.backgroundColor
					};
				})
			);
		expect(marks.length).toBeGreaterThan(0);
		expect(marks.filter(({ border }) => !border)).toEqual([]);
		const checked = marks.filter(({ checked }) => checked);
		const unchecked = marks.filter(({ checked }) => !checked);
		expect(checked.length).toBeGreaterThan(0);
		for (const mark of checked) {
			expect(unchecked.map(({ fill }) => fill)).not.toContain(mark.fill);
		}
		await page.locator('body').focus();
		await page.keyboard.press('Tab');
		const outline = await page.evaluate(
			() => getComputedStyle(document.activeElement!).outlineStyle
		);
		expect(outline).toBe('solid');
	});
});

test('panels turn opaque for less transparency', async ({ page }) => {
	const session = await page.context().newCDPSession(page);
	await session.send('Emulation.setEmulatedMedia', {
		features: [{ name: 'prefers-reduced-transparency', value: 'reduce' }]
	});
	await page.goto('/login');
	const filter = await page.evaluate(() => {
		const probe = document.createElement('div');
		probe.className = 'backdrop-blur-sm';
		document.body.append(probe);
		return getComputedStyle(probe).backdropFilter;
	});
	expect(filter).toBe('none');
});

test.describe('reader palettes', () => {
	test.use({ storageState: library.storageState });

	for (const palette of ['paper', 'white', 'sepia', 'night']) {
		test(`${palette} contrasts as WCAG asks, focus included`, async ({ page }) => {
			await page.addInitScript((profile) => {
				localStorage.setItem('lum.reader.profile', profile);
			}, created().palettes[palette]);
			await open(page, screens.reader);
			const found = await contrastOf(
				page,
				[
					['--reader-text', '--reader-background', 4.5],
					['--focus-ring', '--reader-background', 3]
				],
				'#content'
			);
			expect(found.filter(({ contrast, minimum }) => contrast < minimum)).toEqual([]);
		});
	}
});

test.describe('reader bench', () => {
	test.use({ storageState: library.storageState });

	for (const theme of ['paper', 'desk', 'cabinet', 'plain']) {
		for (const palette of ['paper', 'white', 'sepia', 'night']) {
			test(`the ${theme} theme's bench under the ${palette} palette carries its bars' text`, async ({
				page
			}) => {
				await page.addInitScript(
					([theme, profile]) => {
						localStorage.setItem('lum.theme', theme);
						localStorage.setItem('lum.reader.profile', profile);
					},
					[theme, created().palettes[palette]]
				);
				await page.route('**/api/v1/users/me/settings', async (route) => {
					const response = await route.fetch();
					if (route.request().method() !== 'GET') {
						return route.fulfill({ response });
					}
					route.fulfill({ response, json: { ...(await response.json()), theme } });
				});
				await open(page, screens.reader);
				await expect(page.locator('html')).toHaveAttribute('data-theme', theme);
				const found = await contrastOf(
					page,
					[
						['--bench-foreground', '--bench', 4.5],
						['--reader-text', '--reader-background', 4.5]
					],
					'#content'
				);
				expect(found.filter(({ contrast, minimum }) => contrast < minimum)).toEqual([]);
			});
		}
	}
});

test.describe('a cover', () => {
	test.use({ storageState: library.storageState });

	for (const [answer, delay, moves] of [
		['soon', 100, true],
		['late', 1500, false]
	] as const) {
		test(`${moves ? 'moves' : 'stays'} when lum answers ${answer}`, async ({ page }) => {
			const { documentId } = created();
			await page.route(`**/api/v1/documents/${documentId}`, async (route) => {
				await new Promise((resolve) => setTimeout(resolve, delay));
				await route.continue();
			});
			await page.addInitScript(() => {
				const start = document.startViewTransition.bind(document);
				document.startViewTransition = ((update: () => Promise<void>) => {
					const transition = start(update);
					void transition.ready.then(() => {
						const pairs = document
							.getAnimations()
							.map(({ effect }) => (effect as KeyframeEffect).pseudoElement ?? '');
						document.documentElement.dataset.moved = pairs
							.filter((name) => name.startsWith('::view-transition-group(cover-'))
							.join();
					});
					return transition;
				}) as typeof document.startViewTransition;
			});
			await open(
				page,
				screens.signedIn.find(({ name }) => name === 'documents')!
			);
			await page.locator(`a[data-document][href*="${documentId}"]`).first().click();
			await expect(page.getByRole('heading', { level: 1, name: /Dom Casmurro/ })).toBeVisible();
			const moved = page.locator('html');
			if (moves) {
				await expect(moved).toHaveAttribute(
					'data-moved',
					`::view-transition-group(cover-${documentId})`
				);
			} else {
				await expect(moved).not.toHaveAttribute('data-moved');
			}
		});
	}
});

test.describe('the books on the shelf', () => {
	test.use({ storageState: library.storageState });

	/** Shows a book of each thickness, whatever the library holds. */
	async function shelve(page: Page, pages: (number | undefined)[]) {
		await page.route('**/api/v1/documents?*', async (route) => {
			const response = await route.fetch();
			const list = await response.json();
			const items = pages.map((count, index) => ({
				...list.items[0],
				id: `00000000-0000-7000-8000-00000000000${index}`,
				file: { ...list.items[0].file, pages: count }
			}));
			await route.fulfill({ response, json: { ...list, items } });
		});
	}

	/** Answers the account's settings with this view, leaving those the other tests share alone. */
	async function see(page: Page, view: string) {
		await page.route('**/api/v1/users/me/settings', async (route) => {
			const response = await route.fetch();
			await route.fulfill({ response, json: { ...(await response.json()), book_view: view } });
		});
	}

	/** Where each part of each book is drawn, and the shelf under them. */
	async function drawn(page: Page) {
		return page.evaluate(() => {
			const boxOf = (element: Element) => {
				const { left, right, top, bottom, width, height } = element.getBoundingClientRect();
				return { left, right, top, bottom, width, height };
			};
			const board = document.querySelector('[data-slot="shelf-board"]')!;
			return {
				books: [...document.querySelectorAll('[data-slot="standing-book"]')].map((book) => ({
					stand: boxOf(book),
					cover: boxOf(book.querySelector('[data-slot="cover"]')!),
					back: boxOf(book.querySelector('[data-slot="book-back"]')!),
					side: boxOf(book.querySelector('[data-slot="book-fore-edge"]')!),
					head: boxOf(book.querySelector('[data-slot="book-head"]')!)
				})),
				board: boxOf(board).top,
				shelfTop: parseFloat(getComputedStyle(board, '::before').height) || 0
			};
		});
	}

	for (const { view, side, head, top } of [
		{ view: 'front', side: false, head: false, top: false },
		{ view: 'above', side: false, head: true, top: true },
		{ view: 'above_turned', side: true, head: true, top: true },
		{ view: 'side', side: true, head: false, top: false },
		{ view: 'side_perspective', side: true, head: false, top: true }
	]) {
		test(`show what is seen from ${view}, and so does the shelf`, async ({ page }) => {
			await see(page, view);
			await shelve(page, [120, 600, 1400, undefined]);
			await page.goto('/documents');
			await expect(page.locator('html')).toHaveAttribute('data-book-view', view);
			await expect(page.locator('[data-slot="standing-book"]')).toHaveCount(4);
			const { books, board, shelfTop } = await drawn(page);
			// The pages show as far as they reach past the cover in front of them.
			const [thin, thick, thickest] = books.map((book) => ({
				side: Math.max(0, book.side.right - book.cover.right),
				head: book.head.height && Math.max(0, book.cover.top - book.head.top)
			}));

			expect(thin.side > 1.5).toBe(side);
			expect(thin.head > 1.5).toBe(head);
			if (side) {
				expect(thick.side).toBeGreaterThan(thin.side);
				expect(thickest.side).toBeGreaterThan(thick.side);
			}
			if (head) {
				expect(thick.head).toBeGreaterThan(thin.head);
			}
			expect(shelfTop > 0).toBe(top);
			for (const book of books) {
				expect(book.cover.bottom).toBeLessThanOrEqual(board + 0.5);
				expect(Math.max(book.cover.right, book.back.right)).toBeLessThan(book.stand.right + 12);
				expect(book.cover.left).toBeGreaterThan(book.stand.left - 12);
			}
		});
	}

	for (const view of ['front', 'above_turned']) {
		test(`open a little when pointed at, seen from ${view}`, async ({ page }) => {
			await see(page, view);
			await shelve(page, [600, 600]);
			await page.goto('/documents');
			await expect(page.locator('html')).toHaveAttribute('data-book-view', view);
			await expect(page.locator('[data-slot="standing-book"]')).toHaveCount(2);
			const [pointed, still] = (await drawn(page)).books;
			await page.locator('[data-slot="cover-link"]').first().hover();
			await expect
				.poll(async () => (await drawn(page)).books[0].cover.right)
				.toBeLessThan(pointed.cover.right - 12);
			expect((await drawn(page)).books[1].cover.right).toBeCloseTo(still.cover.right, 0);

			await page.mouse.move(0, 0);
			await expect
				.poll(async () => (await drawn(page)).books[0].cover.right)
				.toBeCloseTo(pointed.cover.right, 0);
			await page.keyboard.press('Tab');
			await page.locator('a[data-document]').first().focus();
			await expect
				.poll(async () => (await drawn(page)).books[0].cover.right)
				.toBeLessThan(pointed.cover.right - 12);
		});
	}

	test('shut on the way to their own screen', async ({ page }) => {
		await see(page, 'above_turned');
		await page.goto('/documents');
		const link = page.locator(`a[data-document="${created().documentId}"]`);
		await page.keyboard.press('Tab');
		await link.focus();
		const front = page.locator('[data-slot="book-front"]', {
			has: page.locator(`[data-book="${created().documentId}"]`)
		});
		await expect(front).not.toHaveCSS('transform', 'none');
		await page.evaluate(() => {
			const start = document.startViewTransition.bind(document);
			document.startViewTransition = ((update: () => Promise<void>) => {
				const transition = start(update);
				transition.ready.then(() => {
					document.documentElement.dataset.played = document
						.getAnimations()
						.map((animation) => (animation as CSSAnimation).animationName)
						.join();
				});
				return transition;
			}) as typeof document.startViewTransition;
		});
		await page.keyboard.press('Enter');
		await expect(page.locator('html')).toHaveAttribute('data-played', /book-shuts/);
		await expect(page.locator('html')).not.toHaveAttribute('data-book-taken');
	});

	test('stay shut for a reader who asked for less motion', async ({ page }) => {
		await page.emulateMedia({ reducedMotion: 'reduce' });
		await shelve(page, [600]);
		await page.goto('/documents');
		await expect(page.locator('html')).toHaveAttribute('data-motion', 'reduce');
		await page.locator('[data-slot="cover-link"]').first().hover();
		await expect(page.locator('[data-slot="book-front"]').first()).toHaveCSS('transform', 'none');
	});

	test('open into their page whole, from any angle', async ({ page }) => {
		await see(page, 'above_turned');
		await page.goto('/documents');
		// Firefox crashes when what moves lies inside a turned book, and the tests run on Chromium.
		await page.evaluate(() => {
			const start = document.startViewTransition.bind(document);
			document.startViewTransition = ((update: () => Promise<void>) => {
				const moving = [...document.querySelectorAll<HTMLElement>('[data-slot]')].filter(
					(element) => element.style.viewTransitionName
				);
				document.documentElement.dataset.moving = moving.map(({ dataset }) => dataset.slot).join();
				return start(update);
			}) as typeof document.startViewTransition;
		});
		await page.locator(`a[data-document="${created().documentId}"]`).click();
		await expect(page.getByRole('heading', { level: 1, name: /Dom Casmurro/ })).toBeVisible();
		await expect(page.locator('html')).toHaveAttribute('data-moving', 'standing-book');
	});
});

test.describe('a book opened to be read', () => {
	test.use({ storageState: library.storageState });

	/** The book's own screen, on a device that reads on sepia paper. */
	async function openRecord(page: Page) {
		await page.addInitScript(
			(id) => localStorage.setItem('lum.reader.profile', id),
			created().palettes.sepia
		);
		const profiles = page.waitForResponse('**/api/v1/users/me/reader-profiles?*');
		await page.goto(`/documents/${created().documentId}`);
		await profiles;
		return page.locator('[data-slot="record-actions"] a[href$="/read"]');
	}

	for (const view of ['front', 'above_turned']) {
		test(`opens a little on its own screen when pointed at, and whole when clicked, with shelves seen from ${view}`, async ({
			page
		}) => {
			await page.route('**/api/v1/users/me/settings', async (route) => {
				const response = await route.fetch();
				await route.fulfill({ response, json: { ...(await response.json()), book_view: view } });
			});
			const read = await openRecord(page);
			await expect(page.locator('html')).toHaveAttribute('data-book-view', view);
			const front = page.locator('[data-slot="record"] [data-slot="book-front"]');
			await expect(front).toHaveCSS('transform', 'none');

			const cover = page.locator('[data-slot="record"] [data-slot="cover-link"]');
			await cover.hover();
			await expect(front).not.toHaveCSS('transform', 'none');
			await page.mouse.move(0, 0);
			await expect(front).toHaveCSS('transform', 'none');

			await page.keyboard.press('Tab');
			await read.focus();
			await expect(front).not.toHaveCSS('transform', 'none');

			await cover.click();
			await expect(page.locator('[data-slot="opening-book"]')).toBeVisible();
			await expect(page).toHaveURL(new RegExp(`/documents/${created().documentId}/read`));
			await expect(page.frameLocator('#book').locator('body')).toContainText(/\w/);
			await page.goBack();
			await expect(page).toHaveURL(new RegExp(`/documents/${created().documentId}$`));
			await expect(front).toBeVisible();
		});
	}

	test('stays shut on its own screen when lum cannot show its format', async ({ page }) => {
		await page.route(`**/api/v1/documents/${created().documentId}`, async (route) => {
			const response = await route.fetch();
			await route.fulfill({ response, json: { ...(await response.json()), readable: false } });
		});
		await page.goto(`/documents/${created().documentId}`);
		const stand = page.locator('[data-slot="book-stand"]');
		await stand.hover();
		await expect(stand.locator('[data-slot="cover-link"]')).toHaveCount(0);
		await expect(stand.locator('[data-slot="book-front"]')).toHaveCSS('transform', 'none');
	});

	test('shows blank pages until its text is drawn', async ({ page }) => {
		let answer = () => {};
		const asked = new Promise<void>((resolve) => (answer = resolve));
		await page.route('**/api/v1/documents/*/publication', async (route) => {
			await asked;
			await route.continue();
		});
		const read = await openRecord(page);
		await read.click();
		const opening = page.locator('[data-slot="opening-book"]');
		await expect(opening.locator('.page')).toHaveCSS('background-color', 'rgb(239, 223, 189)');
		await expect(page).toHaveURL(/\/read/);
		await page.waitForTimeout(800);
		await expect(opening).toBeVisible();

		const spinner = page.locator('main').getByText(en.reader_loading);
		await expect(spinner).toHaveCSS('opacity', '0');

		answer();
		await expect(opening).toHaveCount(0);
		await expect(spinner).toHaveCount(0);
		await expect(page.frameLocator('#book').locator('body')).toContainText(/\w/);
	});

	for (const view of ['front', 'above_turned']) {
		test(`opens from its cover on the shelf, seen from ${view}, and goes back there`, async ({
			page
		}) => {
			await page.route('**/api/v1/users/me/settings', async (route) => {
				const response = await route.fetch();
				await route.fulfill({ response, json: { ...(await response.json()), book_view: view } });
			});
			await page.addInitScript(
				(id) => localStorage.setItem('lum.reader.profile', id),
				created().palettes.sepia
			);
			const profiles = page.waitForResponse('**/api/v1/users/me/reader-profiles?*');
			await page.goto('/documents');
			await profiles;
			await page.getByRole('link', { name: 'Read Dom Casmurro' }).click();
			const opening = page.locator('[data-slot="opening-book"]');
			await expect(opening.locator('.page')).toHaveCSS('background-color', 'rgb(239, 223, 189)');
			await expect(page).toHaveURL(new RegExp(`/documents/${created().documentId}/read`));
			await expect(opening).toHaveCount(0);
			await expect(page.frameLocator('#book').locator('body')).toContainText(/\w/);

			await page.getByRole('link', { name: en.reader_close }).click();
			await expect(page).toHaveURL(/\/documents$/);
		});
	}

	test('opens its own screen instead when lum cannot show its format', async ({ page }) => {
		await page.route('**/api/v1/documents?*', async (route) => {
			const response = await route.fetch();
			const list = await response.json();
			const items = list.items.map((item: object) => ({ ...item, readable: false }));
			await route.fulfill({ response, json: { ...list, items } });
		});
		await page.goto('/documents');
		await page.locator('[data-slot="cover-link"]').first().click();
		await expect(page).toHaveURL(/\/documents\/[0-9a-f-]+$/);
	});

	test('gives way to a key pressed before it is open', async ({ page }) => {
		await page.route('**/api/v1/documents/*/publication', () => {});
		await (await openRecord(page)).click();
		const opening = page.locator('[data-slot="opening-book"]');
		await expect(opening).toBeVisible();
		await page.keyboard.press('ArrowRight');
		await expect(opening).toHaveCount(0);
	});

	test('gives way to the reason it cannot be read', async ({ page }) => {
		await page.route('**/api/v1/documents/*/publication', (route) =>
			route.fulfill({ status: 422, json: { status: 422, title: 'Unprocessable Entity' } })
		);
		await (await openRecord(page)).click();
		await expect(page.getByText(en.reader_unreadable)).toBeVisible();
		await expect(page.locator('[data-slot="opening-book"]')).toHaveCount(0);
	});

	test('changes at once for a reader who asked for less motion', async ({ page }) => {
		await page.emulateMedia({ reducedMotion: 'reduce' });
		await page.route('**/api/v1/documents/*/publication', () => {});
		await (await openRecord(page)).click();
		await expect(page).toHaveURL(/\/read/);
		await expect(page.locator('[data-slot="opening-book"]')).toHaveCount(0);
	});
});

test.describe('a book closed after reading', () => {
	test.use({ storageState: library.storageState });

	/** Opens the book from its shelf, and records how the book that closes looks as it goes. */
	async function readFromShelf(page: Page) {
		await page.addInitScript(
			(id) => localStorage.setItem('lum.reader.profile', id),
			created().palettes.sepia
		);
		const profiles = page.waitForResponse('**/api/v1/users/me/reader-profiles?*');
		await page.goto('/documents');
		await profiles;
		await page.getByRole('link', { name: 'Read Dom Casmurro' }).click();
		await expect(page.locator('[data-slot="opening-book"]')).toHaveCount(0);
		await expect(page.frameLocator('#book').locator('body')).toContainText(/\w/);
		await page.evaluate(() => {
			const seen = new Set<string>();
			new MutationObserver(() => {
				const book = document.querySelector('[data-slot="closing-book"]');
				if (book) {
					seen.add(book.classList.contains('opened') ? 'open' : 'shut');
					if (book.querySelector('[data-slot="cover"]')) {
						seen.add('cover');
					}
					document.documentElement.dataset.closing = [...seen].join(' ');
				}
			}).observe(document.body, { childList: true, subtree: true, attributes: true });
		});
	}

	async function expectShutOnShelf(page: Page) {
		await expect(page).toHaveURL(/\/documents$/);
		await expect(page.locator('html')).toHaveAttribute('data-closing', 'open cover shut');
		await expect(page.locator('[data-slot="closing-book"]')).toHaveCount(0);
		const stand = page.locator(
			`[data-slot="standing-book"]:has([data-book="${created().documentId}"])`
		);
		await expect(stand).toHaveCSS('visibility', 'visible');
	}

	test('shuts back into its cover by the button that closes it', async ({ page }) => {
		await readFromShelf(page);
		await page.getByRole('link', { name: en.reader_close }).click();
		await expectShutOnShelf(page);
	});

	test("shuts back into its cover by the browser's back button", async ({ page }) => {
		await readFromShelf(page);
		await page.goBack();
		await expectShutOnShelf(page);
	});

	test('keeps its thickness all the way to a shelf seen at an angle', async ({ page }) => {
		await page.route('**/api/v1/users/me/settings', async (route) => {
			const response = await route.fetch();
			await route.fulfill({
				response,
				json: { ...(await response.json()), book_view: 'above_turned' }
			});
		});
		await readFromShelf(page);
		await page.evaluate(() => {
			const widthOf = (within: string) =>
				document.querySelector(`${within} [data-slot="book-fore-edge"]`)?.getBoundingClientRect()
					.width;
			new MutationObserver((_, observer) => {
				if (document.querySelector('[data-slot="closing-book"].fading')) {
					observer.disconnect();
					document.documentElement.dataset.thickness = String(
						widthOf('[data-slot="closing-book"]')
					);
				}
			}).observe(document.body, { childList: true, subtree: true, attributes: true });
		});
		await page.goBack();
		await expectShutOnShelf(page);
		const landed = Number(await page.locator('html').getAttribute('data-thickness'));
		const stands = await page
			.locator(
				`[data-slot="standing-book"]:has([data-book="${created().documentId}"]) [data-slot="book-fore-edge"]`
			)
			.evaluate((edge) => edge.getBoundingClientRect().width);
		expect(stands).toBeGreaterThan(1);
		expect(Math.abs(landed - stands)).toBeLessThan(1);
	});

	test('gives way to a key pressed before it is shut', async ({ page }) => {
		await readFromShelf(page);
		await page.route('**/api/v1/documents?*', () => {});
		await page.evaluate(() => {
			new MutationObserver((_, observer) => {
				if (document.querySelector('[data-slot="closing-book"]')) {
					observer.disconnect();
					window.dispatchEvent(new KeyboardEvent('keydown', { key: 'Tab' }));
					requestAnimationFrame(() => {
						const book = document.querySelector('[data-slot="closing-book"]');
						document.documentElement.dataset.gaveWay = String(book === null);
					});
				}
			}).observe(document.body, { childList: true, subtree: true });
		});
		await page.goBack();
		await expect(page.locator('html')).toHaveAttribute('data-gave-way', 'true');
	});

	test('changes at once for a reader who asked for less motion', async ({ page }) => {
		await page.emulateMedia({ reducedMotion: 'reduce' });
		await readFromShelf(page);
		await page.goBack();
		await expect(page).toHaveURL(/\/documents$/);
		await expect(page.getByRole('link', { name: 'Read Dom Casmurro' })).toBeVisible();
		await expect(page.locator('html')).not.toHaveAttribute('data-closing');
	});
});

test.describe('the view of the books', () => {
	test.use({ storageState: library.readerState });

	test('is chosen in the settings and kept for the next visit', async ({ page }) => {
		const html = page.locator('html');
		await page.goto('/settings');
		await expect(html).toHaveAttribute('data-book-view', 'front');
		await choose(page, en.book_view, en.book_view_above_turned);
		await page.getByRole('button', { name: en.save, exact: true }).click();
		await expect(html).toHaveAttribute('data-book-view', 'above_turned');

		await page.route('**/api/v1/users/me/settings', () => {});
		await page.reload();
		await expect(html).toHaveAttribute('data-book-view', 'above_turned');
		await page.unroute('**/api/v1/users/me/settings');
		await page.reload();

		await choose(page, en.book_view, en.book_view_front);
		await page.getByRole('button', { name: en.save, exact: true }).click();
		await expect(html).toHaveAttribute('data-book-view', 'front');
	});
});
