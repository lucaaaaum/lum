import { m, translatePage } from './messages.js';

const { invoke } = window.__TAURI__.core;
const element = (id) => document.getElementById(id);

async function openLocalLibrary() {
	element('failure').hidden = true;
	element('status').textContent = m.opening;
	try {
		// Replacing this page keeps "back" from leading out of the library.
		location.replace(await invoke('open_local_library'));
	} catch (reason) {
		element('status').textContent = '';
		element('reason').textContent = reason;
		element('failure').hidden = false;
		element('retry').focus();
	}
}

translatePage();
element('retry').addEventListener('click', openLocalLibrary);
openLocalLibrary();
