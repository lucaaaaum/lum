import { describe, expect, test } from 'vitest';
import { claudeCodeCommand } from './personal-tokens.js';

describe('claudeCodeCommand', () => {
	test('names the address lum is open at and the token', () => {
		expect(claudeCodeCommand('lum_abc', 'http://localhost:8080')).toBe(
			'claude mcp add --scope user --transport http lum http://localhost:8080/mcp --header "Authorization: Bearer lum_abc"'
		);
	});
});
