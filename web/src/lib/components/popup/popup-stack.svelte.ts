import type { Anchor } from './popup.svelte';

export type Entry<T> = {
	key: number;
	anchor: Anchor;
	/** What the popup was opened from, so pointing at another one closes it. */
	opener: unknown;
	content: T;
	locked: boolean;
};

/** Where the pointer is: on what opens a popup, on a popup, or elsewhere. */
export type Pointer =
	| { on: 'opener'; level: number; opener: unknown }
	| { on: 'popup'; level: number }
	| { on: 'nothing' };

/**
 * Popups that lock, as Crusader Kings III's tooltips do: a popup follows the
 * pointer until it has been open for lockDelay, then stays while the pointer
 * is on it, so the pointer can reach it and open, from a link inside it, a
 * popup of its own, one level deeper, which locks in turn.
 */
export class PopupStack<T> {
	entries: Entry<T>[] = $state([]);
	private pointer: Pointer = { on: 'nothing' };
	private keys = 0;
	private pruneTimer: ReturnType<typeof setTimeout> | undefined;
	private readonly lockTimers = new Map<number, ReturnType<typeof setTimeout>>();

	constructor(
		readonly lockDelay: number,
		// Moving from a link to its popup crosses a gap; the popups wait this
		// long before deciding the pointer has left them.
		private readonly grace = 300
	) {}

	/** Opens a popup at a level, closing what was open there or deeper. */
	show(level: number, opener: unknown, anchor: Anchor, content: T) {
		if (level > this.entries.length) {
			return;
		}
		this.closeFrom(level);
		const key = ++this.keys;
		this.entries.push({ key, anchor, opener, content, locked: false });
		this.lockTimers.set(
			key,
			setTimeout(() => this.lock(key), this.lockDelay)
		);
		// The pointer may have left before what it pointed at arrived.
		this.point(this.pointer);
	}

	private closeFrom(level: number) {
		for (const entry of this.entries.slice(level)) {
			clearTimeout(this.lockTimers.get(entry.key));
			this.lockTimers.delete(entry.key);
		}
		this.entries.splice(level);
	}

	private lock(key: number) {
		const entry = this.entries.find((entry) => entry.key === key);
		if (entry) {
			entry.locked = true;
		}
	}

	/** Tells where the pointer went; popups it left close after the grace. */
	point(pointer: Pointer) {
		this.pointer = pointer;
		clearTimeout(this.pruneTimer);
		this.pruneTimer = setTimeout(() => this.closeFrom(this.kept()), this.grace);
	}

	// A popup stays while the pointer is on what opened it, or, once locked,
	// on it; leaving a popup for its parent closes it, as in the game.
	private kept(): number {
		const pointer = this.pointer;
		switch (pointer.on) {
			case 'opener':
				return this.entries[pointer.level]?.opener === pointer.opener
					? pointer.level + 1
					: pointer.level;
			case 'popup':
				return this.entries[pointer.level]?.locked ? pointer.level + 1 : pointer.level;
			case 'nothing':
				return 0;
		}
	}

	/** Locks every popup open now, as a key does for one reached from the keyboard. */
	lockAll() {
		for (const entry of this.entries) {
			clearTimeout(this.lockTimers.get(entry.key));
			entry.locked = true;
		}
	}

	close() {
		clearTimeout(this.pruneTimer);
		this.pointer = { on: 'nothing' };
		this.closeFrom(0);
	}
}
