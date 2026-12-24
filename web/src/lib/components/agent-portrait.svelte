<script lang="ts">
	import { createQuery } from '@tanstack/svelte-query';
	import { agentPortraitQuery } from '#lib/api/queries.js';
	import { initialsOf } from '#lib/agents.js';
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

<!-- A portrait is an object like a cover: a print in a mount, which the
themes with depth lift off the page as they lift covers; without a picture,
the mount carries the author's initials, as a drawn cover carries its title. -->
<div
	data-slot="portrait"
	data-drawn={url && !broken ? undefined : ''}
	class={cn('relative grid aspect-[4/5] shrink-0 overflow-hidden rounded-md bg-muted', className)}
>
	{#if url && !broken}
		<img
			src={url}
			alt={m.agent_portrait({ name })}
			class="size-full object-cover"
			onerror={() => (broken = true)}
		/>
	{:else}
		<svg
			viewBox="0 0 40 50"
			class="size-full bg-gradient-to-br from-muted to-muted-foreground/15 font-serif text-muted-foreground"
			aria-hidden="true"
		>
			<text
				x="20"
				y="25"
				text-anchor="middle"
				dominant-baseline="central"
				font-size="15"
				fill="currentColor"
			>
				{initialsOf(name)}
			</text>
		</svg>
	{/if}
</div>
