<script lang="ts">
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
	import { createQuery } from '@tanstack/svelte-query';
	import { ApiError, type Problem, api } from '#lib/api/client.js';
	import { describe } from '#lib/api/errors.js';
	import { serverQuery } from '#lib/api/queries.js';
	import AccountForm from '#lib/components/account-form.svelte';
	import * as Alert from '#lib/components/ui/alert/index.js';
	import * as Card from '#lib/components/ui/card/index.js';
	import { tokenIn } from '#lib/invitations.js';
	import { m } from '#lib/paraglide/messages.js';

	const server = createQuery(serverQuery);
	const instance = $derived(server.data?.name ?? 'lum');
	const invitation = $derived(tokenIn(page.url.hash));

	const check = createQuery(() => ({
		queryKey: ['invitation', invitation],
		enabled: invitation !== null,
		queryFn: async () => {
			const { response, error } = await api.POST('/auth/invitations/check', {
				body: { invitation: invitation ?? '' }
			});
			if (!response.ok) {
				throw new ApiError(response.status, error as Problem | undefined);
			}
			return true;
		}
	}));

	$effect(() => {
		if (server.data?.needs_setup) {
			goto(resolve('/(auth)/setup'), { replaceState: true });
		}
	});
</script>

<svelte:head>
	<title>{m.create_account()} · {instance}</title>
</svelte:head>

<Card.Root>
	<Card.Header>
		<h1 class="text-xl leading-normal font-medium">{m.create_account()}</h1>
		<Card.Description>
			{invitation && check.data
				? m.invitation_welcome({ instance })
				: m.create_account_description({ instance })}
		</Card.Description>
	</Card.Header>
	<Card.Content>
		{#if invitation}
			{#if check.error}
				<Alert.Root variant="destructive">
					<Alert.Description>
						{describe(check.error, instance, {
							404: m.invitation_invalid(),
							429: m.invitation_too_many()
						})}
					</Alert.Description>
				</Alert.Root>
			{:else if check.data}
				<AccountForm {instance} {invitation} submitLabel={m.create_account()} />
			{/if}
		{:else if server.data?.registration === 'closed'}
			<Alert.Root>
				<Alert.Description>{m.registration_closed({ instance })}</Alert.Description>
			</Alert.Root>
		{:else if server.data && server.data.registration !== 'open'}
			<Alert.Root>
				<Alert.Description>{m.registration_by_invitation({ instance })}</Alert.Description>
			</Alert.Root>
		{:else if server.data}
			<AccountForm {instance} submitLabel={m.create_account()} />
		{/if}
	</Card.Content>
	<Card.Footer class="text-sm text-muted-foreground">
		{m.have_account()}&nbsp;<a class="underline" href={resolve('/(auth)/login')}>{m.sign_in()}</a>
	</Card.Footer>
</Card.Root>
