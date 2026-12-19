import createClient from 'openapi-fetch';
import { session, signOut } from '#lib/session.svelte.js';
import type { components, paths } from './schema.js';

/** A Problem Details body (RFC 9457), as lum answers every error. */
export type Problem = components['schemas']['ErrorModel'];

/** The API of the lum that served the interface. */
export const api = createClient<paths>({ baseUrl: '/api/v1' });

api.use({
	onRequest({ request }) {
		if (session.token) {
			request.headers.set('Authorization', `Bearer ${session.token}`);
		}
		return request;
	},
	// A token lum refuses has expired or names a deleted account: the user
	// must sign in again.
	onResponse({ response }) {
		if (response.status === 401 && session.token) {
			signOut();
		}
	}
});

/** An error answer from the API, with its problem when it sent one. */
export class ApiError extends Error {
	readonly status: number;
	readonly problem?: Problem;

	constructor(status: number, problem?: Problem) {
		super(problem?.detail ?? problem?.title ?? `HTTP ${status}`);
		this.name = 'ApiError';
		this.status = status;
		this.problem = problem;
	}
}

/**
 * The body of a successful answer, or an ApiError for any other: the shape
 * queries and mutations expect.
 */
export async function bodyOf<T>(
	request: Promise<{ data?: T; error?: unknown; response: Response }>
): Promise<T> {
	const { data, error, response } = await request;
	if (!response.ok || data === undefined) {
		throw new ApiError(response.status, error as Problem | undefined);
	}
	return data;
}
