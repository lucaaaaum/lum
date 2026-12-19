<script lang="ts">
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { createQuery } from '@tanstack/svelte-query';
	import { serverQuery } from '#lib/api/queries.js';
	import AccountForm from '#lib/components/account-form.svelte';
	import * as Alert from '#lib/components/ui/alert/index.js';
	import * as Card from '#lib/components/ui/card/index.js';
	import { m } from '#lib/paraglide/messages.js';

	const server = createQuery(serverQuery);
	const instance = $derived(server.data?.name ?? 'lum');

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
		<Card.Title class="text-xl">{m.create_account()}</Card.Title>
		<Card.Description>{m.create_account_description({ instance })}</Card.Description>
	</Card.Header>
	<Card.Content>
		{#if server.data?.registration === 'closed'}
			<Alert.Root>
				<Alert.Description>{m.registration_closed({ instance })}</Alert.Description>
			</Alert.Root>
		{:else if server.data}
			<AccountForm {instance} submitLabel={m.create_account()} />
		{/if}
	</Card.Content>
	<Card.Footer class="text-sm text-muted-foreground">
		{m.have_account()}&nbsp;<a class="underline" href={resolve('/(auth)/login')}>{m.sign_in()}</a>
	</Card.Footer>
</Card.Root>
