<script lang="ts">
	import { createMutation, createQuery } from '@tanstack/svelte-query';
	import { describe } from '#lib/api/errors.js';
	import { serverQuery } from '#lib/api/queries.js';
	import * as Alert from '#lib/components/ui/alert/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { lastDayOf } from '#lib/days.js';
	import { formatDate } from '#lib/documents.js';
	import { m } from '#lib/paraglide/messages.js';
	import { type PersonalToken, deleteToken } from '#lib/personal-tokens.js';

	let { token }: { token: PersonalToken } = $props();

	const server = createQuery(serverQuery);
	const instance = $derived(server.data?.name ?? 'lum');

	let confirming = $state(false);
	const deleting = createMutation(() => ({ mutationFn: () => deleteToken(token) }));

	const details = $derived(
		[
			m.invitation_created_on({ date: formatDate(token.created_at) }),
			token.expires_at
				? m.invitation_expires_on({ date: formatDate(lastDayOf(token.expires_at)) })
				: null,
			token.last_used_at
				? m.personal_token_used_on({ date: formatDate(token.last_used_at) })
				: m.personal_token_never_used()
		].filter((detail) => detail !== null)
	);
</script>

<li class="grid gap-2 py-3">
	<div class="flex flex-wrap items-center justify-between gap-2">
		<span class="min-w-0 truncate font-medium">{token.label}</span>
		<Button
			variant={confirming ? 'destructive' : 'outline'}
			size="sm"
			disabled={deleting.isPending}
			onclick={() => (confirming ? deleting.mutate() : (confirming = true))}
			onblur={() => (confirming = false)}
		>
			{confirming ? m.invitation_revoke_confirm() : m.invitation_revoke()}
		</Button>
	</div>
	<p class="text-sm text-muted-foreground">{details.join(' · ')}</p>
	{#if deleting.error}
		<Alert.Root variant="destructive">
			<Alert.Description>{describe(deleting.error, instance)}</Alert.Description>
		</Alert.Root>
	{/if}
</li>
