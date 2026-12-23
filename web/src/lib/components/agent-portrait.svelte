<script lang="ts">
	import { createQuery } from '@tanstack/svelte-query';
	import { UserRound } from '@lucide/svelte';
	import { agentPortraitQuery } from '#lib/api/queries.js';
	import { m } from '#lib/paraglide/messages.js';
	import { cn } from '#lib/utils.js';

	let {
		agentId,
		name,
		hasPortrait,
		class: className
	}: {
		agentId: string;
		name: string;
		/** Whether the profile has a portrait; without one nothing is fetched. */
		hasPortrait: boolean;
		class?: string;
	} = $props();

	const portrait = createQuery(() => ({ ...agentPortraitQuery(agentId), enabled: hasPortrait }));

	let url = $state<string>();
	$effect(() => {
		const image = portrait.data;
		if (!image) {
			url = undefined;
			return;
		}
		const objectUrl = URL.createObjectURL(image);
		url = objectUrl;
		return () => URL.revokeObjectURL(objectUrl);
	});
	let broken = $state(false);
</script>

<div class={cn('relative aspect-[4/5] shrink-0 overflow-hidden rounded-md bg-muted', className)}>
	{#if url && !broken}
		<img
			src={url}
			alt={m.agent_portrait({ name })}
			class="size-full object-cover"
			onerror={() => (broken = true)}
		/>
	{:else}
		<div
			class="flex size-full items-center justify-center bg-gradient-to-br from-muted to-muted-foreground/20"
			aria-hidden="true"
		>
			<UserRound class="size-1/2 text-muted-foreground/60" />
		</div>
	{/if}
</div>
