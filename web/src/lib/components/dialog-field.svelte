<!-- @component A setting chosen in a dialog, where every option shows as it looks: the field only names and shows the one in use. -->
<script lang="ts">
	import type { Snippet } from 'svelte';
	import { ChevronRight } from '@lucide/svelte';
	import SteadyText from '#lib/components/steady-text.svelte';
	import { Label } from '#lib/components/ui/label/index.js';
	import * as Dialog from '#lib/components/ui/dialog/index.js';

	let {
		open = $bindable(false),
		id,
		label,
		chosen,
		wide = false,
		children
	}: {
		open?: boolean;
		id: string;
		label: string;
		/** The option in use, inside the button that opens the dialog. */
		chosen: Snippet;
		wide?: boolean;
		children: Snippet;
	} = $props();
</script>

<div class="grid max-w-md min-w-0 content-start gap-2">
	<Label id="{id}-label" for={id}><SteadyText text={label} /></Label>
	<Dialog.Root bind:open>
		<Dialog.Trigger>
			{#snippet child({ props })}
				<button
					{...props}
					{id}
					type="button"
					data-slot="select-trigger"
					class="flex min-h-9 w-full items-center gap-2 rounded-lg border border-input bg-transparent px-2.5 py-1.5 text-left text-sm"
					aria-labelledby="{id}-label {id}-chosen"
				>
					<span id="{id}-chosen" class="flex min-w-0 flex-1 items-center gap-2">
						{@render chosen()}
					</span>
					<ChevronRight class="size-4 shrink-0 text-muted-foreground" aria-hidden="true" />
				</button>
			{/snippet}
		</Dialog.Trigger>
		<Dialog.Content
			class={[
				'max-h-[calc(100dvh-2rem)] grid-cols-[minmax(0,1fr)] overflow-y-auto',
				wide && 'sm:max-w-2xl'
			]
				.filter(Boolean)
				.join(' ')}
		>
			<Dialog.Header><Dialog.Title>{label}</Dialog.Title></Dialog.Header>
			{@render children()}
		</Dialog.Content>
	</Dialog.Root>
</div>
