<!-- @component What a screen's text is written on: a sheet of the theme's own material, so nothing is read straight off its background. -->
<script lang="ts">
	import type { Snippet } from 'svelte';
	import SteadyText from '#lib/components/steady-text.svelte';

	let {
		title,
		description,
		class: className,
		children
	}: {
		title?: string;
		description?: string;
		class?: string;
		children: Snippet;
	} = $props();

	const id = $props.id();
</script>

<section
	data-slot="panel"
	class={[
		'grid min-w-0 grid-cols-[minmax(0,1fr)] gap-6 rounded-lg border bg-card p-4 text-card-foreground sm:p-6',
		className
	]}
	aria-labelledby={title ? id : undefined}
>
	{#if title}
		<div class="grid gap-1">
			<h2 {id} class="text-lg font-medium">{title}</h2>
			{#if description}
				<p class="text-sm text-muted-foreground"><SteadyText text={description} /></p>
			{/if}
		</div>
	{/if}
	{@render children()}
</section>
