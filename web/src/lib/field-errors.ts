import { tick } from 'svelte';
import { ApiError } from './api/client.js';

/**
 * What a failed request says of each field of a form, by the field's name in
 * the request's body: lum's own explanation of each field it refused, and the
 * screen's message for a status that concerns one field (such as a username
 * already taken), so each error is shown, and read, beside its field.
 */
export function fieldErrorsOf(
	error: unknown,
	byStatus: Partial<Record<number, Record<string, string>>> = {}
): Record<string, string> {
	if (!(error instanceof ApiError)) {
		return {};
	}
	const known = byStatus[error.status];
	if (known) {
		return known;
	}
	const fields: Record<string, string> = {};
	if (error.status === 422) {
		for (const { location, message } of error.problem?.errors ?? []) {
			const field = location?.replace(/^body\./, '').split(/[.[]/)[0];
			if (field && !(field in fields)) {
				fields[field] = message ?? '';
			}
		}
	}
	return fields;
}

/** The ids an input's `aria-describedby` lists, leaving out those not shown. */
export function describedBy(...ids: (string | false | undefined)[]): string | undefined {
	const shown = ids.filter(Boolean);
	return shown.length > 0 ? shown.join(' ') : undefined;
}

/**
 * Moves focus to the first field of a form in error, once the errors are
 * drawn, so the user lands where the form needs them (WCAG 3.3.1).
 */
export async function focusFirstInvalid(form: HTMLElement | undefined) {
	await tick();
	form?.querySelector<HTMLElement>('[aria-invalid="true"]')?.focus();
}
