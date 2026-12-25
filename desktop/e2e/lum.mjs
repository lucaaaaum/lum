import { spawn } from 'node:child_process';
import { once } from 'node:events';
import { existsSync, mkdirSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from 'node:fs';
import { createServer } from 'node:net';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { fileURLToPath } from 'node:url';
import { until } from './webdriver.mjs';

export const app =
	process.env.LUM_E2E_APP ??
	fileURLToPath(new URL('../target/debug/lum-desktop', import.meta.url));
export const books = fileURLToPath(new URL('../../web/e2e/fixtures/', import.meta.url));

/** A home of its own for the app, so a test never touches the user's files. */
export function temporaryHome() {
	const path = mkdtempSync(join(tmpdir(), 'lum-desktop-'));
	mkdirSync(join(path, 'Downloads'));
	mkdirSync(join(path, 'config'));
	writeFileSync(join(path, 'config/user-dirs.dirs'), 'XDG_DOWNLOAD_DIR="$HOME/Downloads"\n');
	mkdirSync(join(path, 'bin'));
	const browsed = join(path, 'browsed');
	writeFileSync(join(path, 'bin/xdg-open'), `#!/bin/sh\necho "$1" >> '${browsed}'\n`, { mode: 0o755 });
	return {
		path,
		/** The addresses the app sent to the user's browser. */
		browsed: () => (existsSync(browsed) ? readFileSync(browsed, 'utf8').trim().split('\n') : []),
		env: {
			HOME: path,
			PATH: `${join(path, 'bin')}:${process.env.PATH}`,
			XDG_DATA_HOME: join(path, 'data'),
			XDG_CONFIG_HOME: join(path, 'config'),
			XDG_CACHE_HOME: join(path, 'cache'),
			...(process.env.LUM_E2E_APP ? {} : { LUM_BINARY: process.env.LUM_E2E_BINARY }),
			LUM_METADATA_SOURCES: 'none',
			LUM_METADATA_AGENT_SOURCES: 'none',
			LANG: 'en_US.UTF-8',
			LC_ALL: 'en_US.UTF-8'
		},
		// lum may still be finishing its jobs, and writing, as the app closes.
		remove: () => rmSync(path, { recursive: true, force: true, maxRetries: 10, retryDelay: 200 })
	};
}

export function freePort() {
	return new Promise((resolve, reject) => {
		const server = createServer();
		server.once('error', reject);
		server.listen(0, '127.0.0.1', () => {
			const { port } = server.address();
			server.close(() => resolve(port));
		});
	});
}

/**
 * A lum of its own, as someone's server, with an account that has a reader
 * profile and every external source off.
 */
export async function startServer() {
	const state = mkdtempSync(join(tmpdir(), 'lum-server-'));
	writeFileSync(join(state, 'lum.toml'), '');
	const port = await freePort();
	const address = `http://127.0.0.1:${port}`;
	const lum = spawn(process.env.LUM_E2E_BINARY, {
		env: {
			LUM_CONFIG_FILE: join(state, 'lum.toml'),
			LUM_JWT_SECRET: 'end-to-end-tests-only-secret-0123456789',
			LUM_ADDR: `127.0.0.1:${port}`,
			LUM_DB_PATH: join(state, 'lum.db'),
			LUM_DATA_DIR: join(state, 'data'),
			LUM_METADATA_SOURCES: 'none',
			LUM_METADATA_AGENT_SOURCES: 'none',
			LUM_LOG_LEVEL: 'warn'
		},
		stdio: ['ignore', 'inherit', 'inherit']
	});
	await until('lum', async () => (await fetch(`${address}/api/v1/server`)).ok);

	const account = { username: 'machado', password: 'memorias-postumas-1881' };
	let token;
	async function call(path, body, method = 'POST') {
		const form = body instanceof FormData;
		const response = await fetch(`${address}/api/v1/${path}`, {
			method,
			headers: {
				...(form ? {} : { 'Content-Type': 'application/json' }),
				...(token ? { Authorization: `Bearer ${token}` } : {})
			},
			body: form ? body : JSON.stringify(body)
		});
		if (!response.ok) {
			throw new Error(`${path} answered ${response.status}: ${await response.text()}`);
		}
		return response.json();
	}
	await call('auth/register', { ...account, name: 'Machado de Assis' });
	({ token } = await call('auth/login', account));
	const profile = await call('users/me/reader-profiles', { name: 'Computador' });

	return {
		address,
		token,
		profileId: profile.id,
		changeProfile: (changes) =>
			call(`users/me/reader-profiles/${profile.id}`, changes, 'PATCH'),
		upload(name, type, content) {
			const form = new FormData();
			form.append('file', new File([content], name, { type }));
			return call('documents', form);
		},
		async stop() {
			lum.kill();
			await once(lum, 'exit');
			rmSync(state, { recursive: true, force: true });
		}
	};
}

export const epub = () => readFileSync(join(books, 'dom-casmurro.epub'));

/** A PDF of one page that says `text`. */
export function pdf(text) {
	const content = `BT /F1 24 Tf 40 300 Td (${text}) Tj ET`;
	const objects = [
		'<</Type/Catalog/Pages 2 0 R>>',
		'<</Type/Pages/Kids[3 0 R]/Count 1>>',
		'<</Type/Page/Parent 2 0 R/MediaBox[0 0 300 400]/Contents 4 0 R/Resources<</Font<</F1 5 0 R>>>>>>',
		`<</Length ${content.length}>>stream\n${content}\nendstream`,
		'<</Type/Font/Subtype/Type1/BaseFont/Helvetica>>'
	];
	let file = '%PDF-1.4\n';
	const offsets = objects.map((object, i) => {
		const offset = file.length;
		file += `${i + 1} 0 obj${object}endobj\n`;
		return `${String(offset).padStart(10, '0')} 00000 n \n`;
	});
	const xref = file.length;
	return `${file}xref\n0 6\n0000000000 65535 f \n${offsets.join('')}trailer<</Size 6/Root 1 0 R>>\nstartxref\n${xref}\n%%EOF`;
}
