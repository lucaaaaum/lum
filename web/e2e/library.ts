import { readFileSync } from 'node:fs';
import { fileURLToPath } from 'node:url';
import AxeBuilder from '@axe-core/playwright';
import { expect, test, type Page } from '@playwright/test';

/** The administrator the setup creates, a historical figure, never a real user. */
export const administrator = {
	username: 'machado',
	password: 'memorias-postumas-1881',
	name: 'Machado de Assis'
};

/** The interface's English messages, which the tests' browser speaks, to find controls by name. */
export const en: Record<string, string> = JSON.parse(
	readFileSync(new URL('../messages/en.json', import.meta.url), 'utf8')
);

/** A member who reads, Ada Lovelace, whose settings the tests may change. */
export const reader = {
	username: 'ada',
	password: 'notes-on-the-analytical-engine',
	name: 'Ada Lovelace'
};

export const stateFile = fileURLToPath(new URL('.state/library.json', import.meta.url));

export const library = {
	storageState: fileURLToPath(new URL('.state/session.json', import.meta.url)),
	readerState: fileURLToPath(new URL('.state/reader.json', import.meta.url))
};

/** What the setup created, by id. */
export type Library = {
	token: string;
	documentId: string;
	secondDocumentId: string;
	shelfId: string;
	collectionId: string;
	profileId: string;
	/** A reader profile in each of the palettes lum brings, by palette. */
	palettes: Record<string, string>;
	agentId?: string;
};

/** The token a saved session signs in with. */
export function tokenIn(storageState: string): string {
	const saved = JSON.parse(readFileSync(storageState, 'utf8')) as {
		origins: { localStorage: { name: string; value: string }[] }[];
	};
	return saved.origins[0].localStorage.find((item) => item.name === 'lum.token')!.value;
}

export function created(): Library {
	return JSON.parse(readFileSync(stateFile, 'utf8')) as Library;
}

export type Screen = { name: string; path: (ids: Library) => string | undefined };

/** Every screen of the interface, by the address that opens it. */
export const screens: { signedOut: Screen[]; signedIn: Screen[]; reader: Screen } = {
	signedOut: [
		{ name: 'sign in', path: () => '/login' },
		{ name: 'register', path: () => '/register' }
	],
	signedIn: [
		{ name: 'documents', path: () => '/documents' },
		{ name: 'document', path: (ids) => `/documents/${ids.documentId}` },
		{ name: 'shelves', path: () => '/shelves' },
		{ name: 'shelf', path: (ids) => `/shelves/${ids.shelfId}` },
		{ name: 'groups', path: () => '/annotation-collections' },
		{ name: 'group', path: (ids) => `/annotation-collections/${ids.collectionId}` },
		{ name: 'author', path: (ids) => ids.agentId && `/agents/${ids.agentId}` },
		{ name: 'invitations', path: () => '/invitations' },
		{ name: 'settings', path: () => '/settings' },
		{ name: 'accounts', path: () => '/settings/accounts' },
		{ name: 'system', path: () => '/settings/system' }
	],
	reader: { name: 'reader', path: (ids) => `/documents/${ids.documentId}/read` }
};

/** Opens a screen and waits until it has drawn its heading and is done loading. */
export async function open(page: Page, screen: Screen) {
	const path = screen.path(created());
	test.skip(path === undefined, `the setup created nothing for the ${screen.name} screen`);
	await page.goto(path!);
	await settled(page);
}

/** The WCAG 2.2 A and AA rules axe-core checks, lum's target. */
export const wcagTags = ['wcag2a', 'wcag2aa', 'wcag21a', 'wcag21aa', 'wcag22aa'];

export async function axeViolations(page: Page, exclude: string[] = []) {
	let builder = new AxeBuilder({ page }).withTags(wcagTags);
	for (const selector of exclude) {
		builder = builder.exclude(selector);
	}
	const results = await builder.analyze();
	return results.violations.map((violation) => ({
		rule: violation.id,
		impact: violation.impact,
		help: violation.help,
		nodes: violation.nodes.map((node) => `${node.target.join(' ')}: ${node.failureSummary}`)
	}));
}

/** Waits until the screen has drawn its heading and nothing is still loading. */
export async function settled(page: Page) {
	await expect(page.locator('h1')).toHaveCount(1);
	await page.waitForLoadState('networkidle');
}

/** Chooses an option of a select field, by the names the user sees. */
export async function choose(page: Page, field: string, option: string) {
	await page.getByRole('combobox', { name: field, exact: true }).click();
	// An option's name goes on with what explains it.
	await page.getByRole('option', { name: new RegExp(`^${option}`) }).click();
}

/** Chooses a theme in the settings' dialog, where each shows as it looks. */
export async function chooseTheme(page: Page, theme: string) {
	await page
		.getByRole('main')
		.getByRole('button', { name: new RegExp(`^${en.theme} `) })
		.click();
	await page.getByRole('dialog').getByRole('button', { name: theme }).click();
	await expect(page.getByRole('dialog')).toHaveCount(0);
}

export { expect, test };
