<script lang="ts">
	import { resolve } from '$app/paths';
	import { Globe, Library, Lock } from '@lucide/svelte';
	import { m } from '#lib/paraglide/messages.js';
	import { type Shelf, documentCountOf } from '#lib/shelves.js';

	let { shelf }: { shelf: Shelf } = $props();
</script>

<a
	href={resolve('/(app)/shelves/[shelf_id]', { shelf_id: shelf.id })}
	data-shelf={shelf.id}
	data-slot="shelf-card"
	class="grid rounded-lg border p-4 transition-colors hover:bg-muted/50"
>
	<!-- The label and the handle are what the card-catalog desk draws as a
	drawer; the other themes show the label alone. -->
	<span data-slot="shelf-label" class="grid gap-1">
		<span class="flex items-start justify-between gap-3">
			<span class="min-w-0 font-medium break-words">{shelf.name}</span>
			{#if shelf.instance}
				<Library class="size-4 shrink-0 text-muted-foreground" aria-label={m.shelf_instance()} />
			{:else if shelf.visibility === 'private'}
				<Lock class="size-4 shrink-0 text-muted-foreground" aria-label={m.visibility_private()} />
			{:else}
				<Globe class="size-4 shrink-0 text-muted-foreground" aria-label={m.visibility_public()} />
			{/if}
		</span>
		{#if shelf.description}
			<span class="line-clamp-2 text-sm break-words text-muted-foreground">
				{shelf.description}
			</span>
		{/if}
		<span class="text-xs text-muted-foreground">
			{documentCountOf(shelf)}
		</span>
	</span>
	<span data-slot="shelf-handle" class="hidden" aria-hidden="true"></span>
</a>
