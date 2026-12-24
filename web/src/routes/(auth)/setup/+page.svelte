<script lang="ts">
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { createQuery } from '@tanstack/svelte-query';
	import { serverQuery } from '#lib/api/queries.js';
	import AccountForm from '#lib/components/account-form.svelte';
	import * as Card from '#lib/components/ui/card/index.js';
	import { m } from '#lib/paraglide/messages.js';

	const server = createQuery(serverQuery);
	const instance = $derived(server.data?.name ?? 'lum');

	$effect(() => {
		if (server.data && !server.data.needs_setup) {
			goto(resolve('/(auth)/login'), { replaceState: true });
		}
	});
</script>

<svelte:head>
	<title>{m.setup_title()} · {instance}</title>
</svelte:head>

<Card.Root>
	<Card.Header>
		<h1 class="text-xl leading-normal font-medium">{m.setup_title()}</h1>
		<Card.Description>{m.setup_description({ instance })}</Card.Description>
	</Card.Header>
	<Card.Content>
		<AccountForm {instance} submitLabel={m.setup_submit()} />
	</Card.Content>
</Card.Root>
