<script lang="ts">
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { createQuery } from '@tanstack/svelte-query';
	import { meQuery, queryClient, serverQuery } from '#lib/api/queries.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { m } from '#lib/paraglide/messages.js';
	import { session, signOut } from '#lib/session.svelte.js';
	import type { LayoutProps } from './$types';

	let { children }: LayoutProps = $props();

	const server = createQuery(serverQuery);
	const me = createQuery(() => ({ ...meQuery(), enabled: session.token !== null }));

	// Signing out, or a token lum refuses, ends the session: what the cache
	// holds belongs to that user and must not reach the next one.
	$effect(() => {
		if (!session.token) {
			queryClient.removeQueries({ predicate: (query) => query.queryKey[0] !== 'server' });
			goto(resolve('/(auth)/login'), { replaceState: true });
		}
	});
</script>

{#if session.token}
	<div class="flex min-h-svh flex-col">
		<header class="border-b">
			<div class="mx-auto flex h-14 max-w-5xl items-center justify-between gap-4 px-4">
				<a href={resolve('/(app)/documents')} class="truncate font-semibold">
					{server.data?.name ?? 'lum'}
				</a>
				<div class="flex items-center gap-3 text-sm">
					{#if me.data}
						<span class="truncate text-muted-foreground">{me.data.name ?? me.data.username}</span>
					{/if}
					<Button variant="outline" size="sm" onclick={signOut}>{m.sign_out()}</Button>
				</div>
			</div>
		</header>
		<main class="mx-auto w-full max-w-5xl flex-1 p-4">
			{@render children()}
		</main>
	</div>
{/if}
