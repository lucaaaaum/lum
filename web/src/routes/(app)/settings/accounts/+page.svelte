<script lang="ts">
	import { announced } from '#lib/announcer.svelte.js';
	import { createMutation, createQuery } from '@tanstack/svelte-query';
	import { api, bodyOf } from '#lib/api/client.js';
	import { describe } from '#lib/api/errors.js';
	import {
		invitationsPerPage,
		queryClient,
		serverQuery,
		validInvitationsQuery
	} from '#lib/api/queries.js';
	import InvitationRow from '#lib/components/invitation-row.svelte';
	import Pagination from '#lib/components/pagination.svelte';
	import * as Alert from '#lib/components/ui/alert/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import { m } from '#lib/paraglide/messages.js';

	const server = createQuery(serverQuery);
	const instance = $derived(server.data?.name ?? 'lum');

	let username = $state('');
	let password = $state('');
	let name = $state('');

	const create = createMutation(() => ({
		mutationFn: () =>
			bodyOf(api.POST('/users', { body: { username, password, name: name.trim() || undefined } })),
		onSuccess: () => {
			username = '';
			password = '';
			name = '';
			queryClient.invalidateQueries({ queryKey: ['users'] });
		}
	}));

	let page = $state(0);
	const invitations = createQuery(() => validInvitationsQuery(page));
	const pages = $derived(Math.ceil((invitations.data?.total_count ?? 0) / invitationsPerPage));
</script>

<svelte:head>
	<title>{m.accounts()} · {instance}</title>
</svelte:head>

<div class="grid gap-6">
	<h1 class="text-2xl font-semibold">{m.accounts()}</h1>

	<section class="grid gap-4">
		<div class="grid gap-1">
			<h2 class="text-lg font-medium">{m.account_new()}</h2>
			<p class="text-sm text-muted-foreground">{m.account_new_description()}</p>
		</div>
		<form
			class="grid max-w-md gap-4"
			onsubmit={(event) => {
				event.preventDefault();
				create.mutate();
			}}
		>
			<div class="grid gap-2">
				<Label for="account-username">{m.username()}</Label>
				<Input
					id="account-username"
					bind:value={username}
					autocomplete="off"
					autocapitalize="none"
					spellcheck={false}
					maxlength={100}
					required
				/>
			</div>
			<div class="grid gap-2">
				<Label for="account-password">{m.password()}</Label>
				<Input
					id="account-password"
					type="password"
					bind:value={password}
					autocomplete="new-password"
					minlength={15}
					maxlength={256}
					aria-describedby="account-password-hint"
					required
				/>
				<p id="account-password-hint" class="text-sm text-muted-foreground">
					{m.password_hint()}
				</p>
			</div>
			<div class="grid gap-2">
				<Label for="account-name">{m.name()}</Label>
				<Input id="account-name" bind:value={name} autocomplete="off" maxlength={500} />
			</div>
			{#if create.error}
				<Alert.Root variant="destructive">
					<Alert.Description class="whitespace-pre-line">
						{describe(create.error, instance, {
							403: m.system_settings_admin_only(),
							409: m.username_taken()
						})}
					</Alert.Description>
				</Alert.Root>
			{:else if create.data}
				<p class="text-sm text-muted-foreground" {@attach announced()}>
					{m.account_created({ username: create.data.username })}
				</p>
			{/if}
			<div>
				<Button type="submit" disabled={create.isPending}>{m.account_create()}</Button>
			</div>
		</form>
	</section>

	<section class="grid gap-3 border-t pt-6">
		<div class="grid gap-1">
			<h2 class="text-lg font-medium">{m.invitations_valid()}</h2>
			<p class="text-sm text-muted-foreground">{m.invitations_valid_description({ instance })}</p>
		</div>
		{#if invitations.error}
			<Alert.Root variant="destructive">
				<Alert.Description>
					{describe(invitations.error, instance, { 403: m.system_settings_admin_only() })}
				</Alert.Description>
			</Alert.Root>
		{:else if invitations.data?.total_count === 0}
			<p class="text-muted-foreground">{m.invitations_valid_empty()}</p>
		{:else if invitations.data}
			<ul class="divide-y">
				{#each invitations.data.items as invitation (invitation.id)}
					<InvitationRow {invitation} showCreator />
				{/each}
			</ul>
			<Pagination bind:page {pages} />
		{/if}
	</section>
</div>
