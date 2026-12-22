<script lang="ts">
	import { createMutation, createQuery } from '@tanstack/svelte-query';
	import { describe } from '#lib/api/errors.js';
	import { serverQuery } from '#lib/api/queries.js';
	import * as Alert from '#lib/components/ui/alert/index.js';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { formatDate } from '#lib/documents.js';
	import { type Invitation, revoke, statusLabel } from '#lib/invitations.js';
	import { m } from '#lib/paraglide/messages.js';

	let { invitation, showCreator = false }: { invitation: Invitation; showCreator?: boolean } =
		$props();

	const server = createQuery(serverQuery);
	const instance = $derived(server.data?.name ?? 'lum');

	let confirming = $state(false);
	const revoking = createMutation(() => ({ mutationFn: () => revoke(invitation) }));

	const details = $derived(
		[
			m.invitation_created_on({ date: formatDate(invitation.created_at) }),
			invitation.expires_at
				? m.invitation_expires_on({ date: formatDate(lastDayOf(invitation.expires_at)) })
				: null,
			invitation.max_uses
				? m.invitation_uses_of({ count: invitation.use_count, max: invitation.max_uses })
				: m.invitation_uses({ count: invitation.use_count }),
			showCreator
				? m.invitation_by({ name: invitation.creator.name ?? invitation.creator.username })
				: null
		].filter((detail) => detail !== null)
	);

	// A link created to last through a day expires as the next one starts.
	function lastDayOf(expiresAt: string): string {
		return new Date(new Date(expiresAt).getTime() - 1).toISOString();
	}
</script>

<li class="grid gap-2 py-3">
	<div class="flex flex-wrap items-center justify-between gap-2">
		<div class="flex min-w-0 items-center gap-2">
			<span class="truncate font-medium">{invitation.label ?? m.invitation_untitled()}</span>
			<Badge variant={invitation.status === 'valid' ? 'secondary' : 'outline'}>
				{statusLabel(invitation.status)}
			</Badge>
		</div>
		<!-- An expired or used-up link can never admit anyone again, so there is nothing to revoke. -->
		{#if invitation.status === 'valid' || invitation.status === 'suspended'}
			<Button
				variant={confirming ? 'destructive' : 'outline'}
				size="sm"
				disabled={revoking.isPending}
				onclick={() => (confirming ? revoking.mutate() : (confirming = true))}
				onblur={() => (confirming = false)}
			>
				{confirming ? m.invitation_revoke_confirm() : m.invitation_revoke()}
			</Button>
		{/if}
	</div>
	<p class="text-sm text-muted-foreground">{details.join(' · ')}</p>
	{#if invitation.status === 'suspended'}
		<p class="text-sm text-muted-foreground">{m.invitation_suspended_hint()}</p>
	{/if}
	{#if revoking.error}
		<Alert.Root variant="destructive">
			<Alert.Description>{describe(revoking.error, instance)}</Alert.Description>
		</Alert.Root>
	{/if}
</li>
