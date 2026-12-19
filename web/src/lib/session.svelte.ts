const tokenKey = 'lum.token';

/**
 * The signed-in user's token. It survives reloads in localStorage, which a
 * private window or blocked storage may refuse, and then lasts until the
 * page closes.
 */
export const session = $state<{ token: string | null }>({ token: storedToken() });

function storedToken(): string | null {
	try {
		return localStorage.getItem(tokenKey);
	} catch {
		return null;
	}
}

export function signIn(token: string) {
	session.token = token;
	try {
		localStorage.setItem(tokenKey, token);
	} catch {
		// The session still lasts until the page closes.
	}
}

export function signOut() {
	session.token = null;
	try {
		localStorage.removeItem(tokenKey);
	} catch {
		// Nothing was stored.
	}
}
