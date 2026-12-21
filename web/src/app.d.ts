// See https://svelte.dev/docs/kit/types#app.d.ts
// for information about these interfaces
declare global {
	namespace App {
		// interface Error {}
		// interface Locals {}
		// interface PageData {}
		interface PageState {
			/** How many jumps inside a book led to this entry of the history. */
			readerDepth?: number;
		}
		// interface Platform {}
	}
}

export {};
