import assert from 'node:assert/strict';
import { join } from 'node:path';
import { after, before, test } from 'node:test';
import { app, books, epub, freePort, pdf, startServer, temporaryHome } from './lum.mjs';
import { openApp, until } from './webdriver.mjs';

let server;
let home;
let window;
let documents;

before(async () => {
	home = temporaryHome();
	server = await startServer();
	documents = {
		epub: await server.upload('dom-casmurro.epub', 'application/epub+zip', epub()),
		pdf: await server.upload('capitu.pdf', 'application/pdf', pdf('Capitu e Bentinho'))
	};
	window = await openApp(app, { args: [server.address], env: home.env, port: await freePort() });
	await until('the sign-in screen', async () => (await window.url()).endsWith('/login'));
	await window.run(
		`localStorage.setItem('lum.token', arguments[0]);
		 localStorage.setItem('lum.reader.profile', arguments[1]);`,
		server.token,
		server.profileId
	);
});

after(async () => {
	await window?.close();
	await server?.stop();
	home?.remove();
});

/** Runs a script inside the book's frame, which the reader may still replace. */
async function inBook(script) {
	await window.enter(await window.find('#book'));
	try {
		return await window.run(script);
	} finally {
		await window.leaveFrame();
	}
}

const heading = () => inBook(`return document.querySelector('h1')?.innerText ?? ''`);

test('reads an EPUB and turns to its next chapter', async () => {
	await window.go(`${server.address}/documents/${documents.epub.id}/read`);
	await until('the first chapter', async () => (await heading()).startsWith('I.'));
	await window.click(await window.named('Next page'));
	await until('the second chapter', async () => (await heading()).startsWith('II.'));
});

test('turns the pages of a chapter with the wheel, forth and back', async () => {
	// Letters this large spread the chapter over several pages.
	await server.changeProfile({ flow: 'paged', column_count: 1, font_size: 300 });
	await window.go(`${server.address}/documents/${documents.epub.id}/read?unit=c1&at=0`);
	await until('the first chapter', async () => (await heading()).startsWith('I.'));
	const place = () => window.run(`return Number(new URLSearchParams(location.search).get('at'))`);
	const turned = async (delta) => {
		const from = await place();
		await window.turnWheel(400, 400, delta);
		await until('the next page', async () => Math.sign((await place()) - from) === Math.sign(delta));
	};
	for (const delta of [120, 120, -120, 120, -120, -120]) {
		await turned(delta);
	}
	await server.changeProfile({ restore: ['flow', 'column_count', 'font_size'] });
});

/** What the frame holds, to tell a page never drawn from one drawn blank. */
const drawing = () =>
	inBook(`
		const frame = new Promise((resolve) => requestAnimationFrame(() => resolve(true)));
		const late = new Promise((resolve) => setTimeout(() => resolve(false), 1000));
		return Promise.race([frame, late]).then((animates) => ({
			animates,
			visibility: document.visibilityState,
			pages: [...document.querySelectorAll('.lum-page')].map((page) => [page.clientWidth, page.childElementCount]),
			canvases: [...document.querySelectorAll('canvas')].map((canvas) => [canvas.width, canvas.height])
		}));
	`);

test('draws the pages of a PDF', async () => {
	await window.go(`${server.address}/documents/${documents.pdf.id}/read`);
	const ink = await until('the page', () =>
		inBook(`
			const page = document.querySelector('canvas');
			if (!page?.width) return 0;
			const { data } = page.getContext('2d').getImageData(0, 0, page.width, page.height);
			let dark = 0;
			for (let i = 0; i < data.length; i += 4) {
				if (data[i + 3] > 200 && data[i] < 100) dark++;
			}
			return dark;
		`)
	).catch(async (error) => {
		throw new Error(`${error.message}: ${JSON.stringify(await drawing())}`);
	});
	assert.ok(ink > 100, `only ${ink} dark pixels`);
});

test('uploads a book', async () => {
	await window.go(`${server.address}/documents`);
	await window.type(
		await window.find('input[type=file]'),
		join(books, 'memorias-postumas.epub')
	);
	await until('the book on the list', () =>
		window.run(`return document.body.innerText.includes('Memórias')`)
	);
});
