import { QueryClient } from '@tanstack/svelte-query';
import { api, bodyOf } from './client.js';

/** The cache every screen shares. */
export const queryClient = new QueryClient();

/** The instance the interface belongs to, which anyone may read. */
export const serverQuery = () => ({
	queryKey: ['server'],
	queryFn: () => bodyOf(api.GET('/server'))
});

/** The signed-in user's account. */
export const meQuery = () => ({
	queryKey: ['users', 'me'],
	queryFn: () => bodyOf(api.GET('/users/me'))
});

/** How many documents a page of the list shows. */
export const documentsPerPage = 20;

/** One page of the documents the user sees, newest first. */
export const documentsQuery = (page: number) => ({
	queryKey: ['documents', 'list', page],
	queryFn: () =>
		bodyOf(
			api.GET('/documents', {
				params: { query: { limit: documentsPerPage, offset: page * documentsPerPage } }
			})
		)
});
