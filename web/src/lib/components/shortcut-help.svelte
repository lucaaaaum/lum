<script lang="ts">
	import * as Dialog from '#lib/components/ui/dialog/index.js';
	import { m } from '#lib/paraglide/messages.js';
	import {
		type Action,
		type Place,
		actions,
		fixedKeys,
		preferences,
		registered,
		shownKeys
	} from '#lib/shortcuts.svelte.js';

	let { open = $bindable(), place }: { open: boolean; place: Place } = $props();

	// What works on this screen, in the order of the map, each once.
	const listed = $derived(
		(Object.keys(actions) as Action[]).filter(
			(action) =>
				registered.some((entry) => entry.action === action) && shownKeys(action) !== undefined
		)
	);
	const fixed = $derived(fixedKeys(place));
</script>

{#snippet row(keys: string[], label: string)}
	<div class="flex items-baseline justify-between gap-4 py-1.5">
		<dt>{label}</dt>
		<dd class="flex shrink-0 flex-wrap justify-end gap-1">
			{#each keys as key (key)}
				<kbd class="rounded border bg-muted px-1.5 py-0.5 font-sans text-xs">{key}</kbd>
			{/each}
		</dd>
	</div>
{/snippet}

<Dialog.Root bind:open>
	<Dialog.Content class="max-h-[calc(100dvh-2rem)] overflow-y-auto sm:max-w-md">
		<Dialog.Header>
			<Dialog.Title>{m.shortcuts()}</Dialog.Title>
			<Dialog.Description>
				{preferences.singleKey ? m.shortcuts_hint() : m.shortcuts_single_key_off()}
			</Dialog.Description>
		</Dialog.Header>
		<dl class="divide-y text-sm">
			{#each listed as action (action)}
				{@render row([shownKeys(action)!], actions[action].label())}
			{/each}
			{#each fixed as { keys, label } (label)}
				{@render row(keys, label)}
			{/each}
		</dl>
	</Dialog.Content>
</Dialog.Root>
