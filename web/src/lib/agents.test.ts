import { describe, expect, it } from 'vitest';
import { initialsOf } from './agents.js';

describe('initialsOf', () => {
	it.each([
		['Machado de Assis', 'MA'],
		['José de Alencar', 'JA'],
		['Platão', 'P'],
		['Assis, Machado de', 'AM'],
		['bell hooks', 'b'],
		['Éça de Queirós', 'ÉQ'],
		['', '']
	])('draws %s as %s', (name, initials) => {
		expect(initialsOf(name)).toBe(initials);
	});
});
