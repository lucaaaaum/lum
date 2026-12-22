<script lang="ts">
	import { resolve } from '$app/paths';
	import Popup from './popup/popup.svelte';
	import { PopupStack } from './popup/popup-stack.svelte.js';
	import AgentCard from './agent-card.svelte';
	import { cn } from '#lib/utils.js';

	type Agent = { id: string; name: string };

	let { agent, class: className }: { agent: Agent; class?: string } = $props();

	// The card waits a moment, so a pointer only passing over the link does
	// not open it. It holds no link of its own to open a deeper card, so it
	// stays as soon as it opens, rather than after the reader previews' delay
	// (WCAG 1.4.13: the pointer can always reach it).
	const hoverDelay = 400;
	const lockDelay = 0;
	const cards = new PopupStack<Agent>(lockDelay);
	const cardId = $props.id();

	let link = $state<HTMLAnchorElement>();
	let hoverTimer: ReturnType<typeof setTimeout> | undefined;

	function show() {
		if (!link) {
			return;
		}
		const { left, top, right, bottom } = link.getBoundingClientRect();
		if (cards.entries[0]?.opener !== link) {
			cards.show(0, link, { left, top, right, bottom }, agent);
		}
		cards.point({ on: 'opener', level: 0, opener: link });
	}

	function hide() {
		clearTimeout(hoverTimer);
		cards.close();
	}

	// WCAG 1.4.13: the card also opens on keyboard focus, Escape closes it
	// without moving focus, and it stays while the pointer is over it.
	function onkeydown(event: KeyboardEvent) {
		if (event.key === 'Escape' && cards.entries.length) {
			event.preventDefault();
			hide();
		}
	}
</script>

<svelte:window {onkeydown} />

<a
	bind:this={link}
	href={resolve('/(app)/agents/[agent_id]', { agent_id: agent.id })}
	class={cn('underline-offset-2 hover:underline', className)}
	aria-describedby={cards.entries.length ? cardId : undefined}
	onpointerenter={() => {
		clearTimeout(hoverTimer);
		hoverTimer = setTimeout(show, hoverDelay);
	}}
	onpointerleave={() => {
		clearTimeout(hoverTimer);
		cards.point({ on: 'nothing' });
	}}
	onfocus={show}
	onblur={hide}
	onclick={hide}
>
	{agent.name}
</a>

{#each cards.entries as entry (entry.key)}
	<Popup
		anchor={entry.anchor}
		locked={entry.locked}
		{lockDelay}
		onpointerenter={() => cards.point({ on: 'popup', level: 0 })}
		onpointerleave={() => cards.point({ on: 'nothing' })}
	>
		<AgentCard agent={entry.content} id={cardId} />
	</Popup>
{/each}
