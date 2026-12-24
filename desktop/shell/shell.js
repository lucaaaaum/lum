import { m, translatePage } from './messages.js';

const { invoke } = window.__TAURI__.core;
const element = (id) => document.getElementById(id);

async function start() {
	translatePage();
	element('local').addEventListener('click', openLocalLibrary);
	element('connect').addEventListener('submit', (event) => {
		event.preventDefault();
		connect(element('address').value);
	});

	const { last, servers } = await invoke('saved_libraries');
	const asked = new URLSearchParams(location.search);
	if (asked.has('books')) {
		await openWaitingBooks();
	} else if (asked.has('choose') || !last) {
		await showChoices();
		element('choices').querySelector('h1').focus();
	} else if (last === 'local') {
		await openLocalLibrary();
	} else {
		const server = servers.find(({ address }) => address === last.server);
		await openServer(server ?? { address: last.server, name: last.server });
	}
}

async function openLocalLibrary() {
	showProgress(m.opening);
	try {
		open(await invoke('open_local_library'));
	} catch ({ message, detail }) {
		await showFailure(m[message], detail, element('local'));
	}
}

async function openWaitingBooks() {
	showProgress(m.addingBook);
	try {
		open(await invoke('open_waiting_books'));
	} catch ({ message, detail }) {
		await showFailure(m[message], detail, element('local'));
	}
}

async function openServer({ address, name }) {
	showProgress(m.connecting(name));
	try {
		open(await invoke('open_server', { address }));
	} catch (refusal) {
		await showFailure(`${name}: ${m[refusal]}`, '', serverButton(address));
	}
}

async function connect(address) {
	showProgress(m.connecting(address));
	try {
		open(await invoke('open_server', { address }));
	} catch (refusal) {
		await showChoices();
		element('address').setAttribute('aria-invalid', 'true');
		element('address-error').textContent = m[refusal];
		element('address').focus();
	}
}

/** Replacing this page keeps "back" from leading out of the library. */
function open(address) {
	location.replace(address);
}

function showProgress(message) {
	element('choices').hidden = true;
	element('status').textContent = message;
}

async function showFailure(message, reason, retry) {
	await showChoices();
	element('failure-message').textContent = message;
	element('reason').textContent = reason;
	(retry?.isConnected ? retry : element('local')).focus();
}

async function showChoices() {
	const { servers } = await invoke('saved_libraries');
	element('server-list').replaceChildren(...servers.map(serverItem));
	element('servers').hidden = servers.length === 0;
	element('status').textContent = '';
	for (const id of ['failure-message', 'reason', 'address-error']) {
		element(id).textContent = '';
	}
	element('address').removeAttribute('aria-invalid');
	element('choices').hidden = false;
}

function serverItem(server) {
	const open = document.createElement('button');
	open.type = 'button';
	open.className = 'library';
	open.dataset.address = server.address;
	const name = document.createElement('strong');
	name.textContent = server.name;
	const address = document.createElement('span');
	address.textContent = server.address;
	open.append(name, address);
	open.addEventListener('click', () => openServer(server));

	const remove = document.createElement('button');
	remove.type = 'button';
	remove.className = 'remove';
	remove.textContent = '×';
	remove.setAttribute('aria-label', m.remove(server.name));
	remove.addEventListener('click', async () => {
		await invoke('forget_server', { address: server.address });
		await showChoices();
		element('address').focus();
	});

	const item = document.createElement('li');
	item.append(open, remove);
	return item;
}

function serverButton(address) {
	return document.querySelector(`button[data-address="${CSS.escape(address)}"]`);
}

start();
