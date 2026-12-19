<script lang="ts">
	import { createQuery } from '@tanstack/svelte-query';
	import { serverQuery } from '#lib/api/queries.js';
	import * as Card from '#lib/components/ui/card/index.js';
	import { m } from '#lib/paraglide/messages.js';

	const server = createQuery(serverQuery);
</script>

<svelte:head>
	<title>{server.data?.name ?? 'lum'}</title>
</svelte:head>

<main class="flex min-h-svh items-center justify-center p-6">
	<Card.Root class="w-full max-w-sm">
		<Card.Header>
			<Card.Title>{server.data?.name ?? 'lum'}</Card.Title>
			<Card.Description>{m.tagline()}</Card.Description>
		</Card.Header>
	</Card.Root>
</main>
