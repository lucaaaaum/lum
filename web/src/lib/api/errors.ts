import { m } from '#lib/paraglide/messages.js';
import { ApiError } from './client.js';

/**
 * What to tell the user about a failed request, given the messages the
 * screen has for the statuses it expects. Validation errors carry lum's own
 * explanation of each field at fault.
 */
export function describe(
	error: unknown,
	instance: string,
	byStatus: Partial<Record<number, string>> = {}
): string {
	if (!(error instanceof ApiError)) {
		return m.error_offline({ instance });
	}
	const known = byStatus[error.status];
	if (known) {
		return known;
	}
	if (error.status === 422 && error.problem) {
		const fields =
			error.problem.errors?.map((e) => (e.location ? `${e.location}: ${e.message}` : e.message)) ??
			[];
		return fields.length > 0 ? fields.join('\n') : (error.problem.detail ?? m.error_unexpected());
	}
	return m.error_unexpected();
}
