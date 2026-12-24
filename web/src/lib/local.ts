import { api } from '#lib/api/client.js';
import { signIn } from '#lib/session.svelte.js';

const secretKey = 'local';

/**
 * Enters a lum in local mode with the secret the desktop app opens its
 * address with (`/#local=…`), and takes it out of the address. A secret lum
 * refuses leaves the screens to say what to do.
 */
export async function enterLocally() {
	const secret = secretIn(location.hash);
	if (!secret) {
		return;
	}
	history.replaceState(history.state, '', location.pathname + location.search);
	try {
		const { data } = await api.POST('/auth/local', { body: { secret } });
		if (data) {
			signIn(data.token);
		}
	} catch {
		// lum did not answer, which the first screen shows.
	}
}

/** The secret a fragment carries, if any. */
export function secretIn(fragment: string): string | null {
	return new URLSearchParams(fragment.replace(/^#/, '')).get(secretKey);
}
