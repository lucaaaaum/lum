import { request } from '@playwright/test';
import { axeViolations, created, en, expect, settled, test } from './library.js';

// As an account of its own, Júlia Lopes de Almeida, so what her assistant does
// never meets the other tests.
const julia = { username: 'julia', password: 'a-falencia-romance-1901' };
test.use({ storageState: { cookies: [], origins: [] } });

const baseURL = `http://127.0.0.1:${process.env.LUM_E2E_PORT ?? 4180}`;
let token = '';
let profileId = '';

test.beforeAll(async () => {
	const anonymous = await request.newContext({ baseURL: `${baseURL}/api/v1/` });
	await anonymous.post('auth/register', { data: julia });
	token = (await (await anonymous.post('auth/login', { data: julia })).json()).token;
	const profile = await anonymous.post('users/me/reader-profiles', {
		headers: { Authorization: `Bearer ${token}` },
		data: { name: `Computador ${test.info().project.name}` }
	});
	profileId = (await profile.json()).id;
	await anonymous.dispose();
});

test('an assistant the user connects highlights a passage, until they revoke it @axe', async ({
	page
}) => {
	await page.addInitScript(
		([token, profile]) => {
			localStorage.setItem('lum.token', token);
			localStorage.setItem('lum.reader.profile', profile);
		},
		[token, profileId]
	);
	await page.goto('/settings');
	await settled(page);
	const name = `Claude Code ${test.info().project.name}`;
	await page.getByRole('button', { name: en.personal_token_new }).click();
	const dialog = page.getByRole('dialog', { name: en.personal_token_new });
	await dialog.getByLabel(en.name).fill(name);
	expect(await axeViolations(page)).toEqual([]);
	await dialog.getByRole('button', { name: en.personal_token_create }).click();
	const command = await dialog
		.getByRole('textbox', { name: en.personal_token_command })
		.inputValue();
	expect(await axeViolations(page)).toEqual([]);
	await dialog.getByRole('button', { name: en.done }).click();

	const [, endpoint, authorization] = command.match(/ (http\S+) --header "Authorization: (.+)"$/)!;
	const { documentId } = created();
	const annotate = () =>
		page.request.post(endpoint, {
			headers: {
				Authorization: authorization,
				Accept: 'application/json, text/event-stream'
			},
			data: {
				jsonrpc: '2.0',
				id: 1,
				method: 'tools/call',
				params: {
					name: 'create_annotation',
					arguments: {
						book_id: documentId,
						chapter_id: 'c1',
						quote: 'fechei os olhos três ou quatro vezes',
						note: 'O sono do narrador.'
					}
				}
			}
		});
	const answer = await (await annotate()).json();
	expect(answer.result.isError ?? false, JSON.stringify(answer)).toBe(false);

	await page.goto(`/documents/${documentId}/read?unit=c1&at=0`);
	await settled(page);
	const book = page.frameLocator('#book').locator('body');
	await expect.poll(() => book.evaluate(() => CSS.highlights.size)).toBeGreaterThan(0);

	await page.goto('/settings');
	await settled(page);
	const row = page.getByRole('listitem').filter({ hasText: name });
	await row.getByRole('button', { name: en.invitation_revoke }).click();
	await row.getByRole('button', { name: en.invitation_revoke_confirm }).click();
	await expect(row).toHaveCount(0);
	expect((await annotate()).status()).toBe(401);
});
