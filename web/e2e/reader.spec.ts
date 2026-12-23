import { request, type Page } from '@playwright/test';
import { axeViolations, created, en, expect, settled, test } from './library.js';

// The reader as a screen reader user meets it, as an account of its own,
// Clarice Lispector, so the highlights, profiles and shortcuts others change
// never meet these.
const clarice = { username: 'clarice', password: 'a-hora-da-estrela-1977' };
test.use({ storageState: { cookies: [], origins: [] } });
test.describe.configure({ mode: 'serial' });

const baseURL = 'http://127.0.0.1:4180/api/v1/';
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

async function openBook(page: Page, unit = 'c1') {
	await page.addInitScript(
		([token, id]) => {
			localStorage.setItem('lum.token', token);
			localStorage.setItem('lum.reader.profile', id);
		},
		[token, profileId]
	);
	await page.goto(`/documents/${created().documentId}/read?unit=${unit}&at=0`);
	await settled(page);
	const book = page.frameLocator('#book');
	await expect(book.locator('h1')).toBeVisible();
	await page.locator('#book').focus();
	return book;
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
	const box = (await page.locator('#book').boundingBox())!;
	await page.mouse.click(box.x + box.width / 2, box.y + box.height / 2);
	await expect(banner).toBeVisible();
	await expect(book.locator('h1')).toBeVisible();
});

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
