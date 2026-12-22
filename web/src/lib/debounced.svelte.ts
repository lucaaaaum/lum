/**
 * Text the user types, and the same text once they pause typing, which is
 * what a search sends to lum, so each key does not become a request.
 */
export class Debounced {
	typed = $state('');
	settled = $state('');
	#delay: number;
	#timer: ReturnType<typeof setTimeout> | undefined;

	constructor(delay = 250) {
		this.#delay = delay;
	}

	set(value: string) {
		this.typed = value;
		clearTimeout(this.#timer);
		this.#timer = setTimeout(() => (this.settled = value.trim()), this.#delay);
	}
}
