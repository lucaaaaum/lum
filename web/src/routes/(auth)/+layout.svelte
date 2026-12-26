<script lang="ts">
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { createQuery } from '@tanstack/svelte-query';
	import { serverQuery } from '#lib/api/queries.js';
	import DeviceLanguage from '#lib/components/device-language.svelte';
	import { session } from '#lib/session.svelte.js';
	import type { LayoutProps } from './$types';

	let { children }: LayoutProps = $props();

	const server = createQuery(serverQuery);

	$effect(() => {
		if (session.token) {
			goto(resolve('/(app)'), { replaceState: true });
		}
	});
</script>

<div class="flex min-h-svh flex-col">
	<header class="px-6 pt-6 text-center text-lg font-semibold">{server.data?.name ?? 'lum'}</header>
	<main id="content" class="flex flex-1 items-center justify-center p-6">
		<div class="grid w-full max-w-sm grid-cols-1 gap-4">
			{@render children()}
			<DeviceLanguage />
		</div>
	</main>
</div>
