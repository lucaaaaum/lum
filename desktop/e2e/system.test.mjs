import assert from 'node:assert/strict';
import { readFileSync, readdirSync, writeFileSync } from 'node:fs';
import { join } from 'node:path';
import { after, before, test } from 'node:test';
import { app, books, epub, freePort, pdf, temporaryHome } from './lum.mjs';
import { openApp, until } from './webdriver.mjs';

const book = join(books, 'dom-casmurro.epub');
let home;
let window;

const open = async (...args) =>
	(window = await openApp(app, { args, env: home.env, port: await freePort() }));
const path = async () => new URL(await window.url()).pathname;
const reading = () =>
	until('the book', async () => /^\/documents\/[^/]+\/read$/.test(await path()) && path());

/** Asks the open library's API, once the window has a session there. */
const ask = (address) =>
	until(address, () =>
		window.run(
			`return fetch('/api/v1/' + arguments[0], {
				headers: { Authorization: 'Bearer ' + localStorage.getItem('lum.token') }
			}).then((response) => response.ok && response.json())`,
			address
		)
	);

before(() => {
	home = temporaryHome();
});

after(async () => {
	await window?.close();
	home.remove();
});

test('opens a book from the file manager in the library of this computer', async () => {
	await open(book);
	await reading();
	assert.equal((await ask('documents')).total_count, 1);
});

test('opens the same book again without adding another', async () => {
	const first = await path();
	await window.go(new URL('/documents', await window.url()).href);
	assert.equal(await window.startAgain(book), 0);
	assert.equal(await reading(), first);
	assert.equal((await ask('documents')).total_count, 1);
});

test('shows the documents when several books are opened', async () => {
	const other = join(home.path, 'Capitu "e" Bentinho.pdf');
	writeFileSync(other, pdf('Capitu'));
	await window.startAgain(book, other);
	await until('the documents', async () => (await path()) === '/documents');
	const { items } = await ask('documents');
	assert.deepEqual(items.map((item) => item.original_filename).sort(), [
		'Capitu "e" Bentinho.pdf',
		'dom-casmurro.epub'
	]);
});

test('says when a file is no book', async () => {
	const file = join(home.path, 'notes.txt');
	writeFileSync(file, 'Uma nota');
	await window.startAgain(file);
	await window.find('#choices:not([hidden])');
	const failure = await window.text(await window.find('#failure'));
	assert.match(failure, /EPUB and PDF/);
	assert.match(failure, /notes\.txt/);
	await window.click(await window.find('#local'));
	await until('the documents', async () => (await path()) === '/documents');
});

test('saves a download where the system dialog says', async () => {
	const { items } = await ask('documents');
	const { id } = items.find((item) => item.original_filename === 'dom-casmurro.epub');
	await window.go(new URL(`/documents/${id}`, await window.url()).href);
	await window.click(await window.named('Download'));
	const downloads = join(home.path, 'Downloads');
	const saved = () => readdirSync(downloads);
	// Any sooner, Enter reaches the button still in focus and downloads again.
	await until('the dialog', async () => (await window.activeTitle()) === 'Save File');
	await window.pressKeys('Return');
	const [name] = await until('the file', () => saved().length > 0 && saved());
	assert.deepEqual(readFileSync(join(downloads, name)), epub());
	const aside = join(home.path, 'cache/io.github.lucaaaaum.lum/downloads');
	await until('nothing left aside', () => readdirSync(aside).length === 0);
});

test('opens other sites in the browser, and nothing else', async () => {
	const before = await window.url();
	// As the reader does: the book's frame reports a click on a link, and the
	// page around it opens the address.
	await window.run(`
		addEventListener('message', ({ data }) => data.site && window.open(data.site, '_blank', 'noopener,noreferrer'));
		const frame = document.createElement('iframe');
		frame.id = 'a-book';
		frame.sandbox = 'allow-scripts';
		frame.srcdoc = \`<a href="#" onclick="parent.postMessage({ site: 'https://pt.wikipedia.org/wiki/Capitu' }, '*')">Capitu</a>\`;
		document.querySelector('main').prepend(frame);
	`);
	await window.enter(await window.find('#a-book'));
	await window.click(await window.named('Capitu'));
	await window.leaveFrame();
	await window.run(`location.href = 'https://example.org/'`);
	await window.run(`window.open('file:///etc/passwd')`);
	await until('the browser', () => home.browsed().length >= 2);
	assert.deepEqual(home.browsed().sort(), [
		'https://example.org/',
		'https://pt.wikipedia.org/wiki/Capitu'
	]);
	assert.equal(await window.url(), before);
});

test('keeps the size of the window', async () => {
	const width = () => window.run('return innerWidth');
	const before = await width();
	await window.resize(900, 700);
	await until('the smaller window', async () => (await width()) < before);
	const chosen = await width();
	await window.pressKeys('ctrl+q');
	await window.close();
	await open();
	await until('the window as it was', async () => (await width()) === chosen);
});
