import { request, type Page } from '@playwright/test';
import { axeViolations, created, en, expect, settled, test } from './library.js';

// The reader as a screen reader user meets it, as an account of its own,
// Clarice Lispector, so the highlights, profiles and shortcuts others change
// never meet these.
const clarice = { username: 'clarice', password: 'a-hora-da-estrela-1977' };
test.use({ storageState: { cookies: [], origins: [] } });
test.describe.configure({ mode: 'serial' });

const baseURL = `http://127.0.0.1:${process.env.LUM_E2E_PORT ?? 4180}/api/v1/`;
let token = '';
let profileId = '';

const api = () =>
	request.newContext({ baseURL, extraHTTPHeaders: { Authorization: `Bearer ${token}` } });

test.beforeAll(async () => {
	const anonymous = await request.newContext({ baseURL });
	await anonymous.post('auth/register', { data: clarice });
	token = (await (await anonymous.post('auth/login', { data: clarice })).json()).token;
	await anonymous.dispose();
	const context = await api();
	const { documentId } = created();
	const profile = await context.post('users/me/reader-profiles', {
		data: { name: 'Leitora de tela', flow: 'paged', column_count: 1 }
	});
	profileId = (await profile.json()).id;
	const group = await (
		await context.post('users/me/annotation-collections', {
			data: { name: 'Personagens', color: '#ffd54f' }
		})
	).json();
	const highlight = (exact: string, progression: number, extra: Record<string, unknown> = {}) =>
		context.post(`documents/${documentId}/annotations`, {
			data: {
				motivation: 'highlighting',
				target: { unit_id: 'c1', exact, progression, total_progression: progression / 4 },
				...extra
			}
		});
	await highlight('Cumprimentou-me, sentou-se ao pé de mim', 0.2, { collection_ids: [group.id] });
	await highlight('fechei os olhos três ou quatro vezes', 0.5, {
		body: 'O sono do narrador, que o poeta não perdoa.'
	});
	await context.dispose();
});

const polite = (page: Page) => page.locator('[aria-live="polite"]');

async function openBook(page: Page, unit = 'c1', profile = profileId) {
	await page.addInitScript(
		([token, id]) => {
			localStorage.setItem('lum.token', token);
			localStorage.setItem('lum.reader.profile', id);
		},
		[token, profile]
	);
	await page.goto(`/documents/${created().documentId}/read?unit=${unit}&at=0`);
	await settled(page);
	const book = page.frameLocator('#book');
	await expect(book.locator('h1')).toBeVisible();
	await page.locator('#book').focus();
	return book;
}

for (const palette of ['paper', 'white', 'sepia', 'night'] as const) {
	test(`the page takes the ${palette} palette's color, whatever the book paints itself`, async ({
		page
	}) => {
		const context = await api();
		const profile = await (
			await context.post('users/me/reader-profiles', {
				data: { name: `Página ${palette}`, palette }
			})
		).json();
		await context.dispose();
		const book = await openBook(page, 'c1', profile.id);
		// As Project Gutenberg's books do, unlayered and with their own wrapper.
		await book.locator('body').evaluate((body) => {
			const style = document.createElement('style');
			style.textContent = 'html, body, body > * { background: white; color: black; }';
			document.head.append(style);
			const wrapper = document.createElement('div');
			wrapper.append(...body.childNodes);
			body.append(wrapper);
		});
		const painted = await book.locator('html').evaluate((html) =>
			[html, document.body, document.body.firstElementChild!].map((element) => ({
				background: getComputedStyle(element).backgroundColor,
				color: getComputedStyle(element).color
			}))
		);
		const paper = await page
			.locator('[data-slot="book"]')
			.evaluate((element) => getComputedStyle(element).backgroundColor);
		expect(painted.map(({ background }) => background)).toEqual([
			paper,
			'rgba(0, 0, 0, 0)',
			'rgba(0, 0, 0, 0)'
		]);
		expect(new Set(painted.map(({ color }) => color)).size).toBe(1);
	});
}

test('keeps the book semantics screen readers read', async ({ page }) => {
	const book = await openBook(page, 'c2');
	await expect(book.locator('html')).toHaveAttribute('lang', 'pt-BR');
	await expect(book.locator('section').first()).toHaveAttribute('role', 'doc-chapter');
	await expect(book.locator('aside')).toHaveAttribute('role', 'doc-footnote');
	await expect(book.locator('a#r1')).toHaveAttribute('role', 'doc-noteref');
	await expect(book.locator('aside a')).toHaveAttribute('role', 'doc-backlink');
});

test('announces the page turned to, unless the profile says not to', async ({ page }) => {
	await openBook(page, 'c2');
	await page.keyboard.press('ArrowRight');
	await expect(polite(page)).toHaveText(/^Page 2 of \d+, II\. Do livro$/);

	const context = await api();
	await context.patch(`users/me/reader-profiles/${profileId}`, { data: { announce_pages: false } });
	await page.reload();
	await settled(page);
	await page.locator('#book').focus();
	await page.keyboard.press('ArrowRight');
	await expect(page).toHaveURL(/at=0\.[1-9]/);
	await expect(polite(page)).not.toHaveText(/Page/);
	await context.patch(`users/me/reader-profiles/${profileId}`, {
		data: { restore: ['announce_pages'] }
	});
	await context.dispose();
});

test('turns to the page that holds what has focus, and saves it', async ({ page }) => {
	const book = await openBook(page, 'c2');
	await expect(page).toHaveURL(/at=0\.0000/);
	await book.locator('aside a').focus();
	await expect(page).not.toHaveURL(/at=0\.0000/);
	await expect(book.locator('aside a')).toBeInViewport();
});

test('previews a link reached from the keyboard, enters it and closes it', async ({ page }) => {
	const book = await openBook(page, 'c2');
	await book.locator('a#r1').focus();
	const preview = page.getByRole('tooltip');
	await expect(preview).toContainText('O Engenho Novo é um bairro do Rio de Janeiro.');
	await page.keyboard.press('v');
	await expect(page.locator('[data-preview]').locator(':focus')).toHaveCount(1);
	await page.waitForTimeout(800);
	await expect(preview).toBeVisible();
	await page.keyboard.press('Escape');
	await expect(preview).toHaveCount(0);
	await expect(page.locator('#book')).toBeFocused();
});

test('moves between annotations with j and k and announces each', async ({ page }) => {
	await openBook(page);
	await page.keyboard.press('j');
	await expect(polite(page)).toContainText(
		'Highlight in Personagens: Cumprimentou-me, sentou-se ao pé de mim'
	);
	await page.keyboard.press('j');
	await expect(polite(page)).toContainText(
		'Highlight: fechei os olhos três ou quatro vezes. Note: O sono do narrador'
	);
	await page.keyboard.press('j');
	await expect(polite(page)).toHaveText(en.reader_no_annotation_after);
	await page.keyboard.press('k');
	await expect(polite(page)).toContainText('Highlight in Personagens');

	await page.keyboard.press('o');
	await expect(page.getByRole('dialog', { name: en.annotation })).toBeVisible();
	await expect(page.getByRole('dialog', { name: en.annotation }).locator('textarea')).toBeFocused();
	await page.keyboard.press('Escape');
	await expect(page.getByRole('dialog', { name: en.annotation })).toHaveCount(0);
});

test('highlights and writes a note from a keyboard selection', async ({ page }) => {
	const book = await openBook(page);
	const select = (text: string) =>
		book
			.locator('p')
			.nth(2)
			.evaluate((paragraph, text) => {
				const node = paragraph.firstChild as Text;
				const start = node.data.indexOf(text);
				const range = document.createRange();
				range.setStart(node, start);
				range.setEnd(node, start + text.length);
				const selection = getSelection()!;
				selection.removeAllRanges();
				selection.addRange(range);
			}, text);

	await select('No dia seguinte');
	await expect(polite(page)).toContainText('Passage selected. Press H to highlight it');
	await page.keyboard.press('h');
	await expect(polite(page)).toHaveText(en.reader_highlighted);

	await select('Os vizinhos');
	await expect(polite(page)).toContainText('Passage selected');
	await page.keyboard.press('n');
	const note = page.getByRole('dialog', { name: en.annotation }).locator('textarea');
	await expect(note).toBeFocused();
	await page.keyboard.type('Os vizinhos dão o apelido.');
	await page
		.getByRole('dialog', { name: en.annotation })
		.getByRole('button', { name: en.save })
		.press('Enter');
	await expect(page.getByRole('dialog', { name: en.annotation })).toHaveCount(0);

	const context = await api();
	const listed = await (
		await context.get(`documents/${created().documentId}/annotations`, {
			params: { owner: 'me', motivation: 'highlighting' }
		})
	).json();
	await context.dispose();
	const passages = listed.items.map((item: { target: { exact: string } }) => item.target.exact);
	expect(passages).toEqual(expect.arrayContaining(['No dia seguinte', 'Os vizinhos']));
	expect(
		listed.items.find((item: { target: { exact: string } }) => item.target.exact === 'Os vizinhos')
			.body
	).toBe('Os vizinhos dão o apelido.');
});

test('names margin notes by their passage, in its order', async ({ page }) => {
	await page.setViewportSize({ width: 1400, height: 800 });
	await openBook(page);
	await expect(
		page.getByRole('button', {
			name: en.annotation_edit_note_on.replace('{passage}', 'fechei os olhos três ou quatro…')
		})
	).toBeVisible();
});

test('hides the interface and brings it back every way, never trapping focus', async ({ page }) => {
	await page.setViewportSize({ width: 1400, height: 800 });
	const book = await openBook(page);
	const banner = page.getByRole('banner');
	const hide = page.getByRole('button', { name: en.reader_hide_interface });
	const note = page.locator('[data-note]');
	await expect(note.first()).toBeVisible();

	await hide.click();
	await expect(banner).toBeHidden();
	await expect(page.getByRole('contentinfo')).toBeHidden();
	await expect(note).toHaveCount(0);
	await expect(page.locator('#book')).toBeFocused();
	await expect(polite(page)).toHaveText(/^Interface hidden\. To bring it back, press I or Escape/);
	await expect(page.getByRole('heading', { level: 1 })).toHaveText(/Dom Casmurro/);
	expect(await axeViolations(page)).toEqual([]);

	await page.keyboard.press('Shift+Tab');
	const show = page.getByRole('button', { name: en.reader_show_interface });
	await expect(show).toBeFocused();
	await expect(show).toBeInViewport();
	await page.keyboard.press('Enter');
	await expect(banner).toBeVisible();
	await expect(hide).toBeFocused();

	await page.locator('#book').focus();
	await page.keyboard.press('i');
	await expect(banner).toBeHidden();
	await page.keyboard.press('Escape');
	await expect(banner).toBeVisible();

	await page.keyboard.press('i');
	await expect(banner).toBeHidden();
	// The end of the chapter's title lies in the middle third of the page, away from every highlight.
	const frame = (await page.locator('#book').boundingBox())!;
	const title = await book.locator('h1').evaluate((heading) => {
		const range = heading.ownerDocument.createRange();
		range.selectNodeContents(heading);
		const { right, top, bottom } = range.getBoundingClientRect();
		return { x: right - 4, y: (top + bottom) / 2 };
	});
	await page.mouse.click(frame.x + title.x, frame.y + title.y);
	await expect(banner).toBeVisible();
	await expect(book.locator('h1')).toBeVisible();
});

test('keeps the lines as long as the profile asks in every theme', async ({ page }) => {
	await openBook(page);
	const widthIn = (theme: string) =>
		page.evaluate((theme) => {
			document.documentElement.dataset.theme = theme;
			return document.querySelector('#book')!.getBoundingClientRect().width;
		}, theme);
	const plain = await widthIn('plain');
	for (const theme of ['paper', 'desk', 'cabinet']) {
		expect(await widthIn(theme), theme).toBeCloseTo(plain, 0);
	}
});

test('the wheel turns pages forth and back, again and again', async ({ page }) => {
	await page.setViewportSize({ width: 1400, height: 800 });
	const book = await openBook(page);
	const heading = book.locator('h1');
	const first = await heading.innerText();
	await page.mouse.move(700, 400);
	for (let round = 0; round < 3; round++) {
		await expect(async () => {
			await page.mouse.wheel(0, 120);
			await expect(heading).not.toHaveText(first, { timeout: 300 });
		}).toPass();
		await expect(async () => {
			await page.mouse.wheel(0, -120);
			await expect(heading).toHaveText(first, { timeout: 300 });
		}).toPass();
	}
});

test('lists the bookmarks on their own, and shows none on other pages', async ({ page }) => {
	const context = await api();
	const { documentId } = created();
	const bookmark = await (
		await context.post(`documents/${documentId}/annotations`, {
			data: {
				motivation: 'bookmarking',
				body: 'O segundo capítulo',
				target: { unit_id: 'c2', exact: 'Agora', progression: 0, total_progression: 0.25 }
			}
		})
	).json();
	await page.setViewportSize({ width: 1400, height: 800 });
	await openBook(page);
	await expect(page.locator('[data-note]').first()).toBeVisible();
	await expect(page.locator('[data-slot="bookmark"]')).toHaveCount(0);

	await page.getByRole('button', { name: en.annotations }).click();
	await expect(page.getByRole('dialog', { name: en.annotations })).toBeVisible();
	await expect(page.getByRole('tab', { name: en.bookmarks })).toHaveCount(0);
	await page.keyboard.press('Escape');

	await page.getByRole('button', { name: en.bookmarks, exact: true }).click();
	const list = page.getByRole('dialog', { name: en.bookmarks });
	await expect(list.getByText('O segundo capítulo')).toBeVisible();
	expect(await axeViolations(page)).toEqual([]);
	await list.getByText('O segundo capítulo').click();
	await expect(list).toHaveCount(0);
	await expect(page.locator('[data-slot="bookmark"]')).toHaveCount(1);
	await context.delete(`documents/${documentId}/annotations/${bookmark.id}`);
	await context.dispose();
});

test('the book map ticks the chapter read, folds its key and opens a chapter', async ({ page }) => {
	const context = await api();
	const { documentId } = created();
	const response = await context.post(`documents/${documentId}/reading/page-visits`, {
		data: { visits: [{ page: 0, started_at: new Date().toISOString(), seconds: 90 }] }
	});
	expect(response.status()).toBe(204);
	await context.dispose();
	await openBook(page);

	await page.keyboard.press('l');
	const map = page.getByRole('dialog', { name: en.book_map });
	await expect(map).toBeVisible();
	await expect(map.getByRole('button', { name: en.book_map_show_key })).toHaveAttribute(
		'aria-expanded',
		'false'
	);
	await expect(map.getByRole('button', { name: 'I. Do título' })).toHaveAccessibleDescription(
		'Read, 2 minutes'
	);
	await expect(map.getByRole('button', { name: 'II. Do livro' })).toHaveAccessibleDescription(
		en.book_map_section_unread
	);
	expect(await axeViolations(page)).toEqual([]);

	await map.getByRole('button', { name: 'II. Do livro' }).click();
	await expect(map).toHaveCount(0);
	await expect(page.frameLocator('#book').locator('h1')).toHaveText('II. Do livro');
});

/** Where the lines of the margin start and how tall the notes are, in the pixels of the book's area. */
const marginOf = (page: Page) =>
	page.evaluate(() => ({
		passages: [...document.querySelectorAll<HTMLElement>('[data-slot="margin-line"]')].map((line) =>
			parseFloat(line.style.top)
		),
		notes: [...document.querySelectorAll<HTMLElement>('[data-note]')].map(
			(note) => note.offsetHeight
		),
		height: document.querySelector<HTMLElement>('[data-note]')!.parentElement!.clientHeight
	}));

for (const theme of ['paper', 'desk', 'cabinet', 'plain'] as const) {
	test(`keeps the notes at the foot of a page still in the ${theme} theme`, async ({ page }) => {
		const context = await api();
		const { documentId } = created();
		const annotations = `documents/${documentId}/annotations`;
		await context.patch('users/me/settings', { data: { theme } });
		const { items } = await (await context.get(`${annotations}?unit_id=c1&limit=50`)).json();
		const before = items.filter((item: { body?: string }) => item.body);
		for (const { id } of before) {
			await context.delete(`${annotations}/${id}`);
		}
		const write = async (exact: string, body: string) =>
			(
				await (
					await context.post(annotations, {
						data: {
							motivation: 'highlighting',
							body,
							target: { unit_id: 'c1', exact, progression: 0.1, total_progression: 0.02 }
						}
					})
				).json()
			).id as string;
		const lines = (count: number) => Array(count).fill('- Uma linha').join('\n');
		const upper = await write('Cumprimentou-me, sentou-se ao pé de mim', lines(1));
		const lower = await write('fechei os olhos três ou quatro vezes', lines(3));

		await page.setViewportSize({ width: 1400, height: 800 });
		await openBook(page);
		await expect(page.locator('html')).toHaveAttribute('data-theme', theme);
		await expect(page.locator('[data-note]')).toHaveCount(2);
		await page.evaluate(() => document.fonts.ready);

		// The note above grows until it just pushes the one below off its
		// passage, and the page then ends inside the line that says so.
		let margin = await marginOf(page);
		const apart = margin.passages[1] - margin.passages[0];
		for (let count = 2; margin.notes[0] + 4 <= apart; count++) {
			await context.patch(`${annotations}/${upper}`, { data: { body: lines(count) } });
			await page.reload();
			await expect(page.locator('[data-note]')).toHaveCount(2);
			await page.waitForTimeout(200);
			margin = await marginOf(page);
		}
		const about = page.locator('[data-slot="margin-note-about"]');
		await expect(about).toHaveCount(1);
		const reference = (await about.evaluate((line) => (line as HTMLElement).offsetHeight)) + 4;
		const needed = margin.passages[0] + margin.notes[0] + 8 + margin.notes[1] + 8;
		for (const short of [2, reference / 2, reference - 2]) {
			await page.setViewportSize({
				width: 1400,
				height: Math.round(800 - margin.height + needed - short)
			});
			await page.waitForTimeout(400);
			await expect(page.locator('[data-note]')).toHaveCount(2);
			const places = await page.evaluate(async () => {
				const seen = new Set<string>();
				for (let frame = 0; frame < 30; frame++) {
					await new Promise(requestAnimationFrame);
					seen.add(
						[...document.querySelectorAll<HTMLElement>('[data-note]')]
							.map((note) => `${note.offsetTop}+${note.offsetHeight}`)
							.join()
					);
				}
				return [...seen];
			});
			expect(places, `a page ${short} pixels short`).toHaveLength(1);
		}

		await context.delete(`${annotations}/${upper}`);
		await context.delete(`${annotations}/${lower}`);
		for (const { target, body } of before) {
			await context.post(annotations, { data: { motivation: 'highlighting', body, target } });
		}
		await context.patch('users/me/settings', { data: { theme: 'paper' } });
		await context.dispose();
	});
}

test('opens with the interface hidden when the profile says so', async ({ page }) => {
	const context = await api();
	await context.patch(`users/me/reader-profiles/${profileId}`, { data: { hide_interface: true } });
	await openBook(page);
	await expect(page.getByRole('banner')).toBeHidden();
	await expect(page.locator('main').getByText(/^Interface hidden/)).toBeVisible();
	await page.keyboard.press('a');
	await expect(page.getByRole('dialog', { name: en.annotations })).toBeVisible();
	await page.keyboard.press('Escape');
	await expect(page.getByRole('banner')).toBeVisible();
	await context.patch(`users/me/reader-profiles/${profileId}`, {
		data: { restore: ['hide_interface'] }
	});
	await context.dispose();
});

/** The contrast of an element's text against the paper it is written on, as WCAG computes it. */
async function textContrast(page: Page, text: string, paper: string) {
	return page.evaluate(
		([text, paper]) => {
			const context = document.createElement('canvas').getContext('2d')!;
			const rgb = (color: string) => {
				context.clearRect(0, 0, 1, 1);
				context.fillStyle = color;
				context.fillRect(0, 0, 1, 1);
				return [...context.getImageData(0, 0, 1, 1).data.slice(0, 3)];
			};
			const luminance = (color: number[]) => {
				const [r, g, b] = color.map((value) => {
					const channel = value / 255;
					return channel <= 0.04045 ? channel / 12.92 : ((channel + 0.055) / 1.055) ** 2.4;
				});
				return 0.2126 * r + 0.7152 * g + 0.0722 * b;
			};
			const [a, b] = [
				luminance(rgb(getComputedStyle(document.querySelector(text)!).color)),
				luminance(rgb(getComputedStyle(document.querySelector(paper)!).backgroundColor))
			].sort((x, y) => y - x);
			return (a + 0.05) / (b + 0.05);
		},
		[text, paper]
	);
}

for (const theme of ['paper', 'desk', 'cabinet', 'plain'] as const) {
	test(`marks bookmarks, notes and highlights in the ${theme} theme, legible in light and dark`, async ({
		page
	}) => {
		const context = await api();
		const { documentId } = created();
		await context.patch('users/me/settings', { data: { theme } });
		const bookmark = await (
			await context.post(`documents/${documentId}/annotations`, {
				data: {
					motivation: 'bookmarking',
					target: { unit_id: 'c1', exact: 'Uma noite destas', progression: 0, total_progression: 0 }
				}
			})
		).json();
		const ownPalettes = { light: profileId, dark: '' };
		ownPalettes.dark = (
			await (
				await context.post('users/me/reader-profiles', {
					data: { name: `Noite ${theme}`, palette: 'night', column_count: 1 }
				})
			).json()
		).id;
		await page.setViewportSize({ width: 1400, height: 800 });
		for (const [scheme, profile] of Object.entries(ownPalettes)) {
			const book = await openBook(page, 'c1', profile);
			await expect(page.locator('html')).toHaveAttribute('data-theme', theme);
			await expect(page.locator('[data-slot="bookmark"]')).toBeVisible();
			await expect(page.locator('[data-note]').first()).toBeVisible();
			expect(
				await textContrast(
					page,
					'[data-slot="margin-note-text"]',
					'[data-slot="margin-note-paper"]'
				),
				`note text in ${scheme}`
			).toBeGreaterThanOrEqual(4.5);
			const underlined = await book
				.locator('html')
				.evaluate(() =>
					[...document.adoptedStyleSheets[0].cssRules].some((rule) =>
						rule.cssText.includes('underline')
					)
				);
			// The same mark in every theme: ink, and a line only for a group more (R113).
			expect(underlined).toBe(false);
			expect(await axeViolations(page)).toEqual([]);
		}
		await context.delete(`documents/${documentId}/annotations/${bookmark.id}`);
		await context.delete(`users/me/reader-profiles/${ownPalettes.dark}`);
		await context.patch('users/me/settings', { data: { theme: 'paper' } });
		await context.dispose();
	});
}

/** Where a passage is on the page, in the window's coordinates. */
async function boxOf(page: Page, text: string) {
	const inside = await page
		.frameLocator('#book')
		.locator('body')
		.evaluate((body, text) => {
			const texts = document.createTreeWalker(body, NodeFilter.SHOW_TEXT);
			while (texts.nextNode()) {
				const node = texts.currentNode as Text;
				const start = node.data.indexOf(text);
				if (start >= 0) {
					const range = document.createRange();
					range.setStart(node, start);
					range.setEnd(node, start + text.length);
					const lines = [...range.getClientRects()];
					const last = lines[lines.length - 1];
					return {
						left: lines[0].left,
						middle: lines[0].top + lines[0].height / 2,
						right: last.right,
						bottom: last.bottom
					};
				}
			}
			throw new Error(`${text} is not on the page`);
		}, text);
	const frame = (await page.locator('#book').boundingBox())!;
	return {
		left: frame.x + inside.left,
		middle: frame.y + inside.middle,
		right: frame.x + inside.right,
		bottom: frame.y + inside.bottom
	};
}

test('a highlight in no group and without a note is stretched by its handle', async ({ page }) => {
	const context = await api();
	const { documentId } = created();
	const highlight = await (
		await context.post(`documents/${documentId}/annotations`, {
			data: {
				motivation: 'highlighting',
				target: {
					unit_id: 'c1',
					exact: 'acabou alcunhando-me',
					progression: 0.6,
					total_progression: 0.1
				}
			}
		})
	).json();
	await openBook(page);
	const passage = await boxOf(page, 'acabou alcunhando-me');
	const wider = await boxOf(page, 'acabou alcunhando-me Dom');
	await page.mouse.click(passage.left + 10, passage.middle);
	const form = page.getByRole('dialog', { name: en.annotation });
	await expect(form.getByRole('textbox', { name: en.annotation_note })).toBeFocused();

	const tabs = page.frameLocator('#book').locator('html > [data-material]');
	await expect(tabs).toHaveAttribute('data-material', 'paper');
	await expect(tabs).not.toHaveAttribute('data-still');
	await page.emulateMedia({ reducedMotion: 'reduce' });
	await expect(tabs).toHaveAttribute('data-still');

	const saved = page.waitForResponse((answer) => answer.request().method() === 'PATCH');
	await page.mouse.move(passage.right, passage.bottom + 10);
	await page.mouse.down();
	await page.mouse.move(wider.right - 4, wider.bottom + 10, { steps: 6 });
	await page.mouse.up();
	expect((await (await saved).json()).target.exact).toMatch(/^acabou alcunhando-me Dom/);

	await expect(form.getByRole('button', { name: en.annotation_end_earlier })).toBeHidden();
	await form.getByRole('button', { name: en.annotation_adjust }).click();
	const stepped = page.waitForResponse((answer) => answer.request().method() === 'PATCH');
	await form.getByRole('button', { name: en.annotation_end_earlier }).click();
	expect((await (await stepped).json()).target.exact).toMatch(/^acabou alcunhando-me/);
	expect(await axeViolations(page)).toEqual([]);

	await context.delete(`documents/${documentId}/annotations/${highlight.id}`);
	await context.dispose();
});

test('pointing at a passage with a note shows the note, unless it is written beside the page', async ({
	page
}) => {
	const card = page.getByRole('tooltip').filter({ hasText: 'O sono do narrador' });
	await page.setViewportSize({ width: 700, height: 800 });
	await openBook(page);
	const passage = await boxOf(page, 'fechei os olhos');
	await page.mouse.move(passage.left + 10, passage.middle);
	await expect(card).toBeVisible();
	expect(await axeViolations(page)).toEqual([]);
	await page.keyboard.press('Escape');
	await expect(card).toBeHidden();

	await page.mouse.move(passage.left + 10, passage.middle - 200);
	await page.mouse.move(passage.left + 10, passage.middle);
	await expect(card).toBeVisible();
	await page.mouse.click(passage.left + 10, passage.middle);
	await expect(page.getByRole('dialog', { name: en.annotation })).toBeVisible();
	await expect(card).toBeHidden();

	await page.setViewportSize({ width: 1400, height: 800 });
	await openBook(page);
	await expect(page.locator('[data-slot="margin-note"]').first()).toBeVisible();
	const beside = await boxOf(page, 'fechei os olhos');
	await page.mouse.move(beside.left + 10, beside.middle);
	await expect(page.locator('[data-slot="margin-note"][data-pointed]')).toBeVisible();
	await page.waitForTimeout(700);
	await expect(card).toHaveCount(0);
});

test('the notebook names each group once, and unfolds the search to combine them', async ({
	page
}) => {
	const context = await api();
	const { documentId } = created();
	const irony = await (
		await context.post('users/me/annotation-collections', {
			data: { name: 'Ironia', color: '#4fc3f7' }
		})
	).json();
	const highlight = await (
		await context.post(`documents/${documentId}/annotations`, {
			data: {
				motivation: 'highlighting',
				target: { unit_id: 'c1', exact: 'nomes feios', progression: 0.7, total_progression: 0.2 },
				collection_ids: [irony.id]
			}
		})
	).json();
	await openBook(page);
	await page.keyboard.press('a');
	const panel = page.getByRole('dialog', { name: en.annotations });
	await expect(panel.getByRole('radio', { name: 'Ironia' })).toBeVisible();
	await expect(panel.getByRole('button', { name: 'Ironia', exact: true })).toBeHidden();

	await panel.getByText(en.notebook_more_groups).click();
	await panel.getByRole('button', { name: 'Ironia', exact: true }).click();
	await expect(panel.getByRole('radio', { name: 'Ironia' })).toBeChecked();
	await panel.getByRole('button', { name: 'Personagens', exact: true }).click();
	await expect(panel.getByRole('radio', { checked: true })).toHaveCount(0);
	await expect(panel.getByText('nomes feios')).toBeVisible();
	await expect(panel.getByText('Cumprimentou-me, sentou-se ao pé de mim')).toBeVisible();
	expect(await axeViolations(page)).toEqual([]);

	await context.delete(`documents/${documentId}/annotations/${highlight.id}`);
	await context.delete(`users/me/annotation-collections/${irony.id}`);
	await context.dispose();
});
