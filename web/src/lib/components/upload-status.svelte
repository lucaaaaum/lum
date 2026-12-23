<script lang="ts">
	import { announced } from '#lib/announcer.svelte.js';
	import { LoaderCircle, X } from '@lucide/svelte';
	import * as Alert from '#lib/components/ui/alert/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { m } from '#lib/paraglide/messages.js';
	import type { Uploads } from '#lib/uploads.svelte.js';

	let { uploads }: { uploads: Uploads } = $props();
</script>

{#if uploads.queue.length > 0 || uploads.failed.length > 0}
	<div class="grid gap-3">
		{#if uploads.queue.length > 0}
			<p class="flex items-center gap-2 text-sm text-muted-foreground" {@attach announced()}>
				<LoaderCircle class="size-4 animate-spin" aria-hidden="true" />
				<span class="truncate">
					{m.uploading({ name: uploads.queue[0].file.name, remaining: uploads.queue.length })}
				</span>
			</p>
		{/if}

		{#each uploads.failed as upload (upload.key)}
			<Alert.Root variant="destructive" class="pr-12">
				<Alert.Title class="truncate">{upload.file.name}</Alert.Title>
				<Alert.Description class="whitespace-pre-line">{upload.error}</Alert.Description>
				<Alert.Action>
					<Button
						variant="ghost"
						size="icon-xs"
						aria-label={m.dismiss()}
						onclick={() => uploads.dismiss(upload.key)}
					>
						<X />
					</Button>
				</Alert.Action>
			</Alert.Root>
		{/each}
	</div>
{/if}
