import { describe, expect, it } from 'vitest';
import { secretIn } from './local.js';

describe('secretIn', () => {
	it('finds the secret in the fragment', () => {
		expect(secretIn('#local=um-segredo')).toBe('um-segredo');
	});

	it('leaves other fragments alone', () => {
		expect(secretIn('')).toBeNull();
		expect(secretIn('#content')).toBeNull();
		expect(secretIn('#invitation=um-convite')).toBeNull();
	});
});
