import { untrack } from 'svelte';
import { m } from '#lib/paraglide/messages.js';

/**
 * The actions a key can trigger, with the keys they take until the user
 * chooses others, and where they work. A binding is one key, a key with
 * modifiers (`Alt+t`), or keys pressed one after the other (`g d`). Keys
 * every user expects (the arrows, Page Up and Down, Space, Enter, Escape)
 * are not here: they always do what they do (see `fixedKeys`).
 */
export const actions = {
	help: { keys: '?', where: 'everywhere', label: () => m.shortcut_help() },
	search: { keys: '/', where: 'everywhere', label: () => m.shortcut_search() },
	go_documents: { keys: 'g d', where: 'everywhere', label: () => m.shortcut_go_documents() },
	go_shelves: { keys: 'g s', where: 'everywhere', label: () => m.shortcut_go_shelves() },
	go_groups: { keys: 'g a', where: 'everywhere', label: () => m.shortcut_go_groups() },
	go_settings: { keys: 'g u', where: 'everywhere', label: () => m.shortcut_go_settings() },
	save: { keys: 'Ctrl+s', where: 'everywhere', label: () => m.shortcut_save(), typing: true },
	read: { keys: 'r', where: 'documents', label: () => m.shortcut_read() },
	next_chapter: { keys: ']', where: 'reader', label: () => m.shortcut_next_chapter() },
	previous_chapter: { keys: '[', where: 'reader', label: () => m.shortcut_previous_chapter() },
	contents: { keys: 't', where: 'reader', label: () => m.reader_contents() },
	annotations: { keys: 'a', where: 'reader', label: () => m.annotations() },
	bookmark: { keys: 'b', where: 'reader', label: () => m.shortcut_bookmark() },
	bookmarks: { keys: 'm', where: 'reader', label: () => m.bookmarks() },
	profiles: { keys: 'p', where: 'reader', label: () => m.reader_settings() },
	next_annotation: { keys: 'j', where: 'reader', label: () => m.shortcut_next_annotation() },
	previous_annotation: {
		keys: 'k',
		where: 'reader',
		label: () => m.shortcut_previous_annotation()
	},
	open_annotation: { keys: 'o', where: 'reader', label: () => m.shortcut_open_annotation() },
	highlight: { keys: 'h', where: 'reader', label: () => m.shortcut_highlight() },
	note: { keys: 'n', where: 'reader', label: () => m.shortcut_note() },
	case: { keys: 'e', where: 'reader', label: () => m.shortcut_case() },
	preview: { keys: 'v', where: 'reader', label: () => m.shortcut_preview() },
	interface: { keys: 'i', where: 'reader', label: () => m.shortcut_interface() }
} as const satisfies Record<string, Definition>;

type Definition = {
	keys: string;
	where: Place;
	label: () => string;
	/** Whether its keys also work while the user types into a field. */
	typing?: boolean;
};

export type Action = keyof typeof actions;
export type Place = 'everywhere' | 'documents' | 'reader';

/** The keys that keep their usual meaning, shown in the cheat sheet beside the others. */
export function fixedKeys(where: Place): { keys: string[]; label: string }[] {
	if (where === 'documents') {
		return [
			{ keys: ['←', '→', '↑', '↓'], label: m.shortcut_move_grid() },
			{ keys: ['Home', 'End'], label: m.shortcut_first_last() },
			{ keys: ['Enter'], label: m.shortcut_open_document() }
		];
	}
	if (where === 'reader') {
		return [
			{ keys: ['→', 'Page Down', 'Space'], label: m.reader_next_page() },
			{ keys: ['←', 'Page Up', 'Shift+Space'], label: m.reader_previous_page() },
			{ keys: ['Escape'], label: m.shortcut_escape() }
		];
	}
	return [];
}

/** The user's choices, as their settings hold them. */
export const preferences = $state<{ singleKey: boolean; keys: Partial<Record<Action, string>> }>({
	singleKey: true,
	keys: {}
});

export function keysOf(action: Action): string {
	return preferences.keys[action] ?? actions[action].keys;
}

/** Whether a binding is made only of single characters with no modifier, which WCAG 2.1.4 lets the user turn off. */
export function isSingleKey(binding: string): boolean {
	return binding.split(' ').every((key) => [...key].length === 1);
}

/** The binding as `aria-keyshortcuts` writes it, or nothing for a sequence, which it cannot express. */
export function ariaKeys(action: Action): string | undefined {
	const binding = keysOf(action);
	if (binding.includes(' ') || (isSingleKey(binding) && !preferences.singleKey)) {
		return undefined;
	}
	return binding.replace('Ctrl+', 'Control+');
}

/** The binding as the user reads it, or nothing when it is turned off. */
export function shownKeys(action: Action): string | undefined {
	const binding = keysOf(action);
	if (isSingleKey(binding) && !preferences.singleKey) {
		return undefined;
	}
	return readable(binding);
}

/** A binding with its letters as keyboards print them. */
export function readable(binding: string): string {
	return binding.replace(/(^|[ +])(\p{L})(?= |$)/gu, (key) => key.toUpperCase());
}

type Registered = { action: Action; run: () => void };

/** The screens' handlers, the latest first, so a screen over another wins. */
export const registered = $state<Registered[]>([]);

/**
 * Makes an action's keys run `run` while the caller is on screen; returns
 * what takes it off, for an `$effect` to call.
 */
export function shortcut(action: Action, run: () => void): () => void {
	const entry = { action, run };
	// Untracked, so the effect that registers never depends on the list it changes.
	untrack(() => registered.unshift(entry));
	return () =>
		untrack(() => {
			const index = registered.indexOf(entry);
			if (index >= 0) {
				registered.splice(index, 1);
			}
		});
}

/** The keys of a keyboard event, as a binding names one key. */
export function keyOf(
	event: Pick<KeyboardEvent, 'key' | 'ctrlKey' | 'altKey' | 'metaKey'>
): string {
	return [event.ctrlKey && 'Ctrl', event.altKey && 'Alt', event.metaKey && 'Meta', event.key]
		.filter(Boolean)
		.join('+');
}

const SEQUENCE_PAUSE = 1500;
let pending: string[] = [];
let pendingSince = 0;

/**
 * Runs the action whose keys the user just finished pressing, and says
 * whether one ran, so the caller keeps the key from doing anything else.
 * Keys pressed while a dialog covers the screen are never shortcuts, and
 * those typed into a field or held with Meta only for the actions that say
 * so, for which Meta is the Mac's Ctrl.
 */
export function pressShortcut(
	event: Pick<KeyboardEvent, 'key' | 'ctrlKey' | 'altKey' | 'metaKey'> & {
		target?: EventTarget | null;
	},
	now = Date.now()
): boolean {
	if (['Shift', 'Control', 'Alt', 'Meta'].includes(event.key) || inside(event.target, dialogs)) {
		return false;
	}
	const whileTyping = event.metaKey || inside(event.target, fields);
	if (now - pendingSince > SEQUENCE_PAUSE) {
		pending = [];
	}
	const key = keyOf({
		key: event.key,
		altKey: event.altKey,
		ctrlKey: event.ctrlKey || event.metaKey,
		metaKey: false
	});
	const pressed = [...pending, key].join(' ');
	const usable = registered.filter(({ action }) => {
		const single = isSingleKey(keysOf(action));
		return whileTyping ? worksWhileTyping(action) && !single : preferences.singleKey || !single;
	});
	const found = usable.find(({ action }) => keysOf(action) === pressed);
	if (found) {
		pending = [];
		found.run();
		return true;
	}
	if (usable.some(({ action }) => keysOf(action).startsWith(pressed + ' '))) {
		pending = pressed.split(' ');
		pendingSince = now;
		return true;
	}
	pending = [];
	return false;
}

const fields = 'input, textarea, select, [contenteditable=""], [contenteditable="true"]';
const dialogs = '[role="dialog"], [role="alertdialog"]';

function inside(target: EventTarget | null | undefined, selector: string): boolean {
	return target instanceof Element && target.closest(selector) !== null;
}

function worksWhileTyping(action: Action): boolean {
	const definition: Definition = actions[action];
	return definition.typing ?? false;
}
