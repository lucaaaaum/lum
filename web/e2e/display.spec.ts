import { choose, created, en, expect, library, open, screens, test, tokenIn } from './library.js';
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

		await choose(page, en.theme, en.theme_desk);
		await page.getByRole('button', { name: en.save, exact: true }).click();
		await expect(page.locator('html')).toHaveAttribute('data-theme', 'desk');
		expect(await page.evaluate(() => localStorage.getItem('lum.theme'))).toBe('desk');

		await page.reload();
		await expect(page.locator('html')).toHaveAttribute('data-theme', 'desk');
		await choose(page, en.theme, en.theme_paper);
		await page.getByRole('button', { name: en.save, exact: true }).click();
		await expect(page.locator('html')).toHaveAttribute('data-theme', 'paper');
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

		await page.getByRole('button', { name: /^Light or dark/ }).click();
		await page.getByRole('radio', { name: en.color_scheme_light }).click();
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
