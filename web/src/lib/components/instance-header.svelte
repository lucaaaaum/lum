<!-- @component The head of the administrator's screens: the way back to their own settings, and between the instance's. -->
<script lang="ts">
	import SteadyLabel from '#lib/components/steady-label.svelte';
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
	import { ChevronLeft } from '@lucide/svelte';
	import { createQuery } from '@tanstack/svelte-query';
	import { serverQuery } from '#lib/api/queries.js';
	import { m } from '#lib/paraglide/messages.js';

	let { title }: { title: string } = $props();

	const server = createQuery(serverQuery);
	const screens = $derived([
		{ href: resolve('/(app)/settings/system'), label: m.settings_general() },
		...(server.data?.local
			? []
			: [{ href: resolve('/(app)/settings/accounts'), label: m.accounts() }])
	]);
</script>

<a
	href={resolve('/(app)/settings')}
	data-slot="plate"
	class="flex w-fit items-center gap-1 text-sm text-muted-foreground hover:text-foreground"
>
	<ChevronLeft class="size-4" aria-hidden="true" />{m.settings()}
</a>
<div class="flex flex-wrap items-center justify-between gap-4">
	<h1 data-slot="plate" class="text-2xl font-semibold">{title}</h1>
	<nav
		data-slot="segments"
		aria-label={m.system_settings()}
		class="flex w-fit flex-wrap gap-1 rounded-lg p-1"
	>
		{#each screens as screen (screen.href)}
			<a
				href={screen.href}
				class="flex items-center rounded-md px-4 py-1.5 text-sm font-medium text-foreground/75 hover:text-foreground aria-[current=page]:bg-card aria-[current=page]:text-card-foreground aria-[current=page]:shadow-sm"
				aria-current={page.url.pathname === screen.href ? 'page' : undefined}
			>
				<SteadyLabel label={screen.label} />
			</a>
		{/each}
	</nav>
</div>
