import assert from 'node:assert/strict';
import { readFileSync, writeFileSync } from 'node:fs';
import { join } from 'node:path';
import { after, before, test } from 'node:test';
import { app, books, freePort, temporaryHome } from './lum.mjs';
import { openApp, until } from './webdriver.mjs';

let home;
let window;

const open = async () => {
	await window?.close();
	window = await openApp(app, { env: home.env, port: await freePort() });
};
/** Chooses this computer, once the page shows the choice. */
const choose = async () => window.click(await window.find('#choices:not([hidden]) #local'));
const inLibrary = () =>
	until('the library', async () => new URL(await window.url()).pathname === '/documents');
const answers = (address) =>
	fetch(address).then(
		() => true,
		() => false
	);

before(() => {
	home = temporaryHome();
});

after(async () => {
	await window?.close();
	home.remove();
});

test('opens a library of its own with nobody signing up or in', async () => {
	await open();
	await choose();
	await inLibrary();
	assert.equal(new URL(await window.url()).hash, '', 'the secret stays in the address');
	await window.type(await window.find('input[type=file]'), join(books, 'dom-casmurro.epub'));
	await until('the book', () =>
		window.run(`return document.body.innerText.includes('Dom Casmurro')`)
	);
	assert.equal(await window.run(`return document.body.innerText.includes('Sign out')`), false);
});

test('gives the pages of a lum no command', async () => {
	const refusal = await window.run(`
		return window.__TAURI_INTERNALS__.invoke('open_local_library').then(
			() => 'allowed',
			(reason) => String(reason)
		);
	`);
	assert.match(refusal, /not allowed/);
});

test('shows the window already open when started again', { timeout: 10_000 }, async () => {
	assert.equal(await window.startAgain(), 0);
	assert.equal((await window.windows()).length, 1);
});

test('stops lum with the app, and finds the library where it was', async () => {
	const { origin } = new URL(await window.url());
	await window.close();
	await until('lum to stop', async () => !(await answers(origin)));

	await open();
	await inLibrary();
	assert.equal(new URL(await window.url()).origin, origin);
	await until('the book', () =>
		window.run(`return document.body.innerText.includes('Dom Casmurro')`)
	);
	await window.close();
});

test('says why when lum does not start, and tries again', async () => {
	const settings = join(home.env.XDG_CONFIG_HOME, 'io.github.lucaaaaum.lum/lum.toml');
	assert.equal(readFileSync(settings, 'utf8'), '');
	writeFileSync(settings, 'nonsense = true\n');
	await open();
	const reason = await window.find('#reason');
	await until('the reason', async () => (await window.text(reason)).includes('lum.log'));
	assert.match(await window.text(await window.find('#failure')), /could not be opened/);

	writeFileSync(settings, '');
	await choose();
	await inLibrary();
});
