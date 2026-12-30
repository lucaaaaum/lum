<script lang="ts">
	import SteadyLabel from '#lib/components/steady-label.svelte';
	import { createQuery } from '@tanstack/svelte-query';
	import { Plus } from '@lucide/svelte';
	import { describe } from '#lib/api/errors.js';
	import {
		invitationsPerPage,
		meQuery,
		myInvitationsQuery,
		serverQuery
	} from '#lib/api/queries.js';
	import InvitationForm from '#lib/components/invitation-form.svelte';
	import InvitationRow from '#lib/components/invitation-row.svelte';
	import Pagination from '#lib/components/pagination.svelte';
	import Panel from '#lib/components/panel.svelte';
	import * as Alert from '#lib/components/ui/alert/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { mayInvite } from '#lib/invitations.js';
	import { m } from '#lib/paraglide/messages.js';

	const server = createQuery(serverQuery);
	const instance = $derived(server.data?.name ?? 'lum');
	const me = createQuery(meQuery);
	const allowed = $derived(
		server.data && me.data ? mayInvite(server.data.registration, me.data.role) : false
	);

	let page = $state(0);
	const invitations = createQuery(() => myInvitationsQuery(page));
	const pages = $derived(Math.ceil((invitations.data?.total_count ?? 0) / invitationsPerPage));

	let creating = $state(false);
</script>

<svelte:head>
	<title>{m.invitations()} · {instance}</title>
</svelte:head>

<div class="grid grid-cols-1 gap-6">
	<div class="flex flex-wrap items-center justify-between gap-4">
		<h1 data-slot="plate" class="text-2xl font-semibold">{m.invitations()}</h1>
		{#if allowed}
			<Button onclick={() => (creating = true)}>
				<Plus /><SteadyLabel label={m.invitation_new()} />
			</Button>
		{/if}
	</div>
	<Panel>
		<p class="text-sm text-muted-foreground">{m.invitations_description({ instance })}</p>

		{#if server.data && me.data && !allowed}
			<Alert.Root>
				<Alert.Description>{m.invitations_not_allowed({ instance })}</Alert.Description>
			</Alert.Root>
		{/if}

		{#if invitations.error}
			<Alert.Root variant="destructive">
				<Alert.Description>{describe(invitations.error, instance)}</Alert.Description>
			</Alert.Root>
		{:else if invitations.data?.total_count === 0}
			<p class="text-muted-foreground">{m.invitations_empty()}</p>
		{:else if invitations.data}
			<ul class="divide-y">
				{#each invitations.data.items as invitation (invitation.id)}
					<InvitationRow {invitation} />
				{/each}
			</ul>
			<Pagination bind:page {pages} />
		{/if}
	</Panel>
</div>

<InvitationForm bind:open={creating} />
