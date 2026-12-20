import type { Flow } from './reader.svelte';

const flowKey = 'lum.reader.flow';

/**
 * How the user moves through books on this device, until reader profiles
 * keep it on the server. Pages unless they chose otherwise.
 */
export const readerFlow = $state<{ value: Flow }>({ value: storedFlow() });

function storedFlow(): Flow {
	try {
		return localStorage.getItem(flowKey) === 'scrolled' ? 'scrolled' : 'paged';
	} catch {
		return 'paged';
	}
}

export function chooseFlow(flow: Flow) {
	readerFlow.value = flow;
	try {
		localStorage.setItem(flowKey, flow);
	} catch {
		// The choice still lasts until the page closes.
	}
}
