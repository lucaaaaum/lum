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
