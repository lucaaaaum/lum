import { ApiError, api } from '#lib/api/client.js';
import { queryClient } from '#lib/api/queries.js';
import type { components } from '#lib/api/schema.js';

export type PersonalToken = components['schemas']['PersonalTokenDto'];

/** What the user runs once to let Claude Code use this lum, in every project of theirs. */
export function claudeCodeCommand(secret: string, origin = location.origin): string {
	return `claude mcp add --scope user --transport http lum ${origin}/mcp --header "Authorization: Bearer ${secret}"`;
}

/** Deletes a token, which stops working at once. */
export async function deleteToken(token: PersonalToken) {
	const { response } = await api.DELETE('/users/me/personal-tokens/{token_id}', {
		params: { path: { token_id: token.id } }
	});
	if (!response.ok) {
		throw new ApiError(response.status);
	}
	await queryClient.invalidateQueries({ queryKey: ['personal-tokens'] });
}
