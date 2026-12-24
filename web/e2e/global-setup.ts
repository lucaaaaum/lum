import { mkdir, readFile, writeFile } from 'node:fs/promises';
import { request, type FullConfig } from '@playwright/test';
import { administrator, library, reader, stateFile, type Library } from './library.js';

/**
 * Fills the empty lum the tests run against with what every screen needs to
 * show something: the administrator's account, a book, a shelf, a group of
 * highlights and a reader profile, and saves the session the tests sign in
 * with.
 */
export default async function setup(config: FullConfig) {
	const baseURL = config.projects[0].use.baseURL!;
	const api = await request.newContext({ baseURL: `${baseURL}/api/v1/` });
	await mkdir(new URL('.state/', import.meta.url), { recursive: true });

	await expectOk(api.post('auth/register', { data: administrator }));
	const { token } = await json<{ token: string }>(
		api.post('auth/login', {
			data: { username: administrator.username, password: administrator.password }
		})
	);
	const headers = { Authorization: `Bearer ${token}` };

	const ownerNote =
		'Falta a página 35 desta cópia. Quem souber de uma edição melhor, fale comigo. '.repeat(3);
	const document = await json<{ id: string; manifestation?: { id: string } }>(
		api.post('documents', {
			headers,
			multipart: {
				file: {
					name: 'dom-casmurro.epub',
					mimeType: 'application/epub+zip',
					buffer: await readFile(new URL('fixtures/dom-casmurro.epub', import.meta.url))
				},
				visibility: 'public',
				owner_note: ownerNote
			}
		})
	);
	// A second book, that only the tests reading it with the keyboard open,
	// so no other test moves its place meanwhile.
	const second = await json<{ id: string }>(
		api.post('documents', {
			headers,
			multipart: {
				file: {
					name: 'memorias-postumas.epub',
					mimeType: 'application/epub+zip',
					buffer: await readFile(new URL('fixtures/memorias-postumas.epub', import.meta.url))
				},
				visibility: 'public'
			}
		})
	);
	const shelf = await json<{ id: string }>(
		api.post('shelves', { headers, data: { name: 'Romances brasileiros' } })
	);
	await expectOk(api.put(`shelves/${shelf.id}/documents/${document.id}`, { headers }));
	const collection = await json<{ id: string }>(
		api.post('users/me/annotation-collections', {
			headers,
			data: { name: 'Personagens', color: '#ffd54f' }
		})
	);
	const profile = await json<{ id: string }>(
		api.post('users/me/reader-profiles', { headers, data: { name: 'Computador' } })
	);
	const palettes: Record<string, string> = {};
	for (const palette of ['paper', 'white', 'sepia', 'night']) {
		palettes[palette] = (
			await json<{ id: string }>(
				api.post('users/me/reader-profiles', {
					headers,
					data: { name: `Paleta ${palette}`, palette }
				})
			)
		).id;
	}
	const agents = await json<{ items: { id: string }[] }>(
		api.get('agents', { headers, params: { q: 'Machado' } })
	);

	// A second account, whose settings the keyboard tests change without
	// touching the administrator's.
	await expectOk(api.post('auth/register', { data: reader }));
	const readerSession = await json<{ token: string }>(
		api.post('auth/login', { data: { username: reader.username, password: reader.password } })
	);
	await writeFile(
		library.readerState,
		JSON.stringify({
			cookies: [],
			origins: [
				{ origin: baseURL, localStorage: [{ name: 'lum.token', value: readerSession.token }] }
			]
		})
	);

	const saved: Library = {
		token,
		documentId: document.id,
		secondDocumentId: second.id,
		shelfId: shelf.id,
		collectionId: collection.id,
		profileId: profile.id,
		palettes,
		agentId: agents.items[0]?.id
	};
	await writeFile(stateFile, JSON.stringify(saved));
	await writeFile(
		library.storageState,
		JSON.stringify({
			cookies: [],
			origins: [
				{
					origin: baseURL,
					localStorage: [
						{ name: 'lum.token', value: token },
						{ name: 'lum.reader.profile', value: profile.id }
					]
				}
			]
		})
	);
	await api.dispose();
}

async function expectOk(response: Promise<import('@playwright/test').APIResponse>) {
	const answer = await response;
	if (!answer.ok()) {
		throw new Error(`${answer.url()} answered ${answer.status()}: ${await answer.text()}`);
	}
	return answer;
}

async function json<T>(response: Promise<import('@playwright/test').APIResponse>): Promise<T> {
	return (await expectOk(response)).json() as Promise<T>;
}
