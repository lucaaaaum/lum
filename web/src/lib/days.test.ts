import { describe, expect, it } from 'vitest';
import { formatDay, stampOf, today } from './days.js';

describe('days', () => {
	it('are the ones where the user is, whatever the hour', () => {
		expect(today(new Date(2026, 11, 26, 23, 59))).toBe('2026-12-26');
		expect(today(new Date(2026, 0, 5, 0, 0))).toBe('2026-01-05');
	});

	it('read the same in every time zone', () => {
		expect(formatDay('1899-12-01', 'en')).toBe('Dec 1, 1899');
	});

	it('are stamped short, in the order of the language', () => {
		expect(stampOf('2026-12-26', 'pt-BR')).toBe('26 DEZ 2026');
		expect(stampOf('2026-03-02', 'en')).toBe('MAR 02 2026');
	});
});
