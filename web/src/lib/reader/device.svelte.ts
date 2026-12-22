const profileKey = 'lum.reader.profile';

/**
 * The reader profile this device reads with. Each device keeps its own,
 * because screen sizes alone cannot tell a tablet from a small laptop, so the
 * server never guesses it.
 */
export const deviceProfile = $state<{ id: string | null }>({ id: storedProfile() });

function storedProfile(): string | null {
	try {
		return localStorage.getItem(profileKey);
	} catch {
		return null;
	}
}

export function useProfile(id: string) {
	deviceProfile.id = id;
	try {
		localStorage.setItem(profileKey, id);
	} catch {
		// The choice still lasts until the page closes.
	}
}

const othersKey = 'lum.reader.others-annotations';

/** Whether this device shows other readers' public highlights and notes on the page. */
export const othersAnnotations = $state<{ shown: boolean }>({ shown: othersStored() });

function othersStored(): boolean {
	try {
		return localStorage.getItem(othersKey) === 'true';
	} catch {
		return false;
	}
}

export function showOthersAnnotations(shown: boolean) {
	othersAnnotations.shown = shown;
	try {
		localStorage.setItem(othersKey, String(shown));
	} catch {
		// The choice still lasts until the page closes.
	}
}
