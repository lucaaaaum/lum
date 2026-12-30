<script lang="ts">
	import SteadyLabel from '#lib/components/steady-label.svelte';
	import { ChevronLeft, ChevronRight } from '@lucide/svelte';
	import { Button } from '#lib/components/ui/button/index.js';
	import { m } from '#lib/paraglide/messages.js';

	let { page = $bindable(), pages }: { page: number; pages: number } = $props();
</script>

{#if pages > 1}
	<nav
		class="flex flex-wrap items-center justify-between gap-3 text-sm"
		aria-label={m.pagination()}
	>
		<Button variant="outline" size="sm" disabled={page === 0} onclick={() => page--}>
			<ChevronLeft /><SteadyLabel label={m.previous()} />
		</Button>
		<span data-slot="plate" class="min-w-min grow basis-0 text-center text-muted-foreground">
			{m.page_of({ page: page + 1, pages })}
		</span>
		<Button variant="outline" size="sm" disabled={page + 1 >= pages} onclick={() => page++}>
			{m.next()}<ChevronRight />
		</Button>
	</nav>
{/if}
