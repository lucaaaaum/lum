import { resolve } from '$app/paths';
import { ApiError, api } from '#lib/api/client.js';
import { queryClient } from '#lib/api/queries.js';
import type { components } from '#lib/api/schema.js';
import { m } from '#lib/paraglide/messages.js';

export type Invitation = components['schemas']['InvitationDto'];
type Registration = components['schemas']['RegistrationSettingDto']['value'];
type Role = components['schemas']['UserDto']['role'];

/** Whether the registration setting accepts links from a user of this role, as lum decides. */
export function mayInvite(registration: Registration, role: Role): boolean {
	switch (registration) {
		case 'admin_invitations':
			return role === 'admin';
		case 'invitations':
		case 'open':
			return true;
		default:
			return false;
	}
}

/**
 * The address that hands the link's secret to the registration screen. The
 * secret goes in the fragment, which browsers never send to a server, so it
 * stays out of every access log on the way.
 */
export function linkFor(token: string): string {
	const register = new URL(resolve('/(auth)/register'), location.origin);
	register.hash = new URLSearchParams({ invitation: token }).toString();
	return register.toString();
}

/** The secret a registration address carries in its fragment (`#invitation=…`), if any. */
export function tokenIn(fragment: string): string | null {
	return new URLSearchParams(fragment.replace(/^#/, '')).get('invitation');
}

/** Revokes a link for good and refreshes every list that shows links. */
export async function revoke(invitation: Invitation) {
	const { response } = await api.DELETE('/invitations/{invitation_id}', {
		params: { path: { invitation_id: invitation.id } }
	});
	if (!response.ok) {
		throw new ApiError(response.status);
	}
	await queryClient.invalidateQueries({ queryKey: ['invitations'] });
}

export function statusLabel(status: Invitation['status']): string {
	return {
		valid: m.invitation_status_valid(),
		revoked: m.invitation_status_revoked(),
		expired: m.invitation_status_expired(),
		used_up: m.invitation_status_used_up(),
		suspended: m.invitation_status_suspended()
	}[status];
}
