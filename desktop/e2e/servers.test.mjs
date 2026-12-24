import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { after, before, test } from 'node:test';
import { app, freePort, startServer, temporaryHome } from './lum.mjs';
import { openApp, until } from './webdriver.mjs';

let home;
let server;
let window;

const open = async () =>
	(window = await openApp(app, { env: home.env, port: await freePort() }));
const atSignIn = () =>
	until('the server', async () => (await window.url()) === `${server.address}/login`);

async function connectTo(address) {
	await window.find('#choices:not([hidden])');
	await window.run(`document.getElementById('address').value = ''`);
	await window.type(await window.find('#address'), address);
	await window.click(await window.named('Connect'));
}

const axe = readFileSync(
	new URL('../../web/node_modules/axe-core/axe.min.js', import.meta.url),
	'utf8'
);

/** What axe-core finds against WCAG 2.2 AA, as in the interface's own tests. */
const accessibilityFaults = () =>
	window.run(`${axe};
		return axe
			.run({ runOnly: ['wcag2a', 'wcag2aa', 'wcag21a', 'wcag21aa', 'wcag22aa', 'best-practice'] })
			.then(({ violations }) => violations.map(({ id, nodes }) => id + ': ' + nodes[0].html));
	`);

before(async () => {
	home = temporaryHome();
	server = await startServer();
	await open();
});

after(async () => {
	await window?.close();
	await server?.stop();
	home.remove();
});

test('asks where the books are the first time', async () => {
	const title = await window.find('#choices:not([hidden]) h1');
	assert.equal(await window.text(title), 'Where are your books?');
	assert.equal(await window.run(`return document.activeElement.tagName`), 'H1');
	assert.equal(await window.run(`return document.getElementById('servers').hidden`), true);
});

test('ties what is wrong with an address to its field', async () => {
	const nobody = await freePort();
	for (const [address, expected] of [
		['ftp://livros.example', /not an address/],
		[`http://127.0.0.1:${nobody}`, /Nothing answered/]
	]) {
		await connectTo(address);
		const error = await window.find('#address-error');
		await until(expected, async () => expected.test(await window.text(error)));
		assert.equal(await window.run(`return document.activeElement.id`), 'address');
		assert.equal(
			await window.run(`return document.activeElement.getAttribute('aria-invalid')`),
			'true'
		);
	}
});

test('connects to a server by an address without a scheme', async () => {
	await connectTo(new URL(server.address).host);
	await atSignIn();
});

test('opens the last library again by itself', async () => {
	await window.close();
	await open();
	await atSignIn();
});

test('goes back to the choice from the menu and forgets a server', async () => {
	await window.pressKeys('ctrl+shift+l');
	const saved = await window.find('#choices:not([hidden]) .library[data-address]');
	assert.match(await window.text(saved), /^lum\s*http/);
	assert.deepEqual(await accessibilityFaults(), []);
	await window.click(await window.named('Remove lum from the list'));
	await until('the list to empty', () =>
		window.run(`return document.getElementById('servers').hidden`)
	);
});

test('zooms from the menu', async () => {
	const width = () => window.run('return innerWidth');
	const before = await width();
	await window.pressKeys('ctrl+equal');
	await until('a larger page', async () => (await width()) < before);
	await window.pressKeys('ctrl+0');
	await until('the page as it was', async () => (await width()) === before);
});

test('fills the screen with nothing but the page, and comes back', async () => {
	const size = () => window.run('return innerWidth + "x" + innerHeight');
	const before = await size();
	await window.pressKeys('F11');
	await until('the full screen', async () => (await size()) === '1400x1000');
	await window.pressKeys('F11');
	await until('the window as it was', async () => (await size()) === before);
});
