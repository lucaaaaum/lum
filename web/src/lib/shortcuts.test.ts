import { afterEach, describe, expect, it, vi } from 'vitest';
import { preferences, pressShortcut, readable, shortcut } from './shortcuts.svelte.js';

vi.stubGlobal('Element', class {});

const press = (key: string, held: Partial<Record<'ctrlKey' | 'metaKey', boolean>> = {}) =>
	pressShortcut({ key, ctrlKey: false, altKey: false, metaKey: false, ...held });

describe('pressShortcut', () => {
	const registered: (() => void)[] = [];
	const on = (action: Parameters<typeof shortcut>[0]) => {
		const run = vi.fn();
		registered.push(shortcut(action, run));
		return run;
	};
	afterEach(() => {
		registered.splice(0).forEach((remove) => remove());
		preferences.keys = {};
		preferences.singleKey = true;
	});

	it('saves with Ctrl+S, and with Command and S on a Mac', () => {
		const save = on('save');
		expect(press('s', { ctrlKey: true })).toBe(true);
		expect(press('s', { metaKey: true })).toBe(true);
		expect(save).toHaveBeenCalledTimes(2);
	});

	it('leaves the other actions out of the keys held with Meta', () => {
		preferences.keys = { search: 'Ctrl+f' };
		const search = on('search');
		expect(press('f', { metaKey: true })).toBe(false);
		expect(press('f', { ctrlKey: true })).toBe(true);
		expect(search).toHaveBeenCalledOnce();
	});

	it('keeps Ctrl+S when single keys are off', () => {
		preferences.singleKey = false;
		const save = on('save');
		const help = on('help');
		expect(press('?')).toBe(false);
		expect(press('s', { ctrlKey: true })).toBe(true);
		expect(help).not.toHaveBeenCalled();
		expect(save).toHaveBeenCalledOnce();
	});
});

describe('readable', () => {
	it.each([
		['g d', 'G D'],
		['Ctrl+s', 'Ctrl+S'],
		['Alt+t', 'Alt+T'],
		['?', '?'],
		['Page Down', 'Page Down']
	])('shows %s as %s', (binding, shown) => expect(readable(binding)).toBe(shown));
});
