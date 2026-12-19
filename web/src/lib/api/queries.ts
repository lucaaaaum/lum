import { api, bodyOf } from './client.js';

/** The instance the interface belongs to, which anyone may read. */
export const serverQuery = () => ({
	queryKey: ['server'],
	queryFn: () => bodyOf(api.GET('/server'))
});
