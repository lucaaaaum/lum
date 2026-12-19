<script lang="ts">
	import { createQuery } from '@tanstack/svelte-query';
	import { meQuery, serverQuery } from '#lib/api/queries.js';
	import { m } from '#lib/paraglide/messages.js';

	const server = createQuery(serverQuery);
	const me = createQuery(meQuery);
</script>

<svelte:head>
	<title>{server.data?.name ?? 'lum'}</title>
</svelte:head>

{#if me.data}
	<p class="text-muted-foreground">
		{m.signed_in_as({ name: me.data.name ?? me.data.username })}
	</p>
{/if}
