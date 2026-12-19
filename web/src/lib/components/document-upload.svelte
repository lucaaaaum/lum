<script lang="ts">
	import { createQuery } from '@tanstack/svelte-query';
	import { LoaderCircle, Upload, X } from '@lucide/svelte';
	import { api, bodyOf } from '#lib/api/client.js';
	import { describe } from '#lib/api/errors.js';
	import { queryClient, serverQuery } from '#lib/api/queries.js';
	import * as Alert from '#lib/components/ui/alert/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { cn } from '#lib/utils.js';
	import { m } from '#lib/paraglide/messages.js';

	type Upload = { key: number; file: File; error?: string };

	const server = createQuery(serverQuery);
	const instance = $derived(server.data?.name ?? 'lum');

	let queue = $state<Upload[]>([]);
	let failed = $state<Upload[]>([]);
	let sending = $state(false);
	let dragging = $state(false);
	let nextKey = 0;

	function add(files: FileList | null | undefined) {
		for (const file of files ?? []) {
			queue.push({ key: nextKey++, file });
		}
		if (!sending) {
			send();
		}
	}

	// One file at a time, so a big batch neither floods lum nor competes for
	// the user's bandwidth.
	async function send() {
		sending = true;
		while (queue.length > 0) {
			const upload = queue[0];
			try {
				await bodyOf(
					api.POST('/documents', {
						body: { file: '' },
						bodySerializer: () => {
							const form = new FormData();
							form.append('file', upload.file);
							return form;
						}
					})
				);
				queryClient.invalidateQueries({ queryKey: ['documents'] });
			} catch (error) {
				failed.push({
					...upload,
					error: describe(error, instance, {
						413: m.upload_too_large(),
						415: m.upload_unsupported()
					})
				});
			}
			queue.shift();
		}
		sending = false;
	}
</script>

<div class="grid gap-3">
	<label
		class={cn(
			'flex cursor-pointer flex-col items-center gap-2 rounded-lg border border-dashed p-6 text-center text-sm text-muted-foreground transition-colors focus-within:ring-[3px] focus-within:ring-ring/50 hover:bg-muted/50',
			dragging && 'border-primary bg-muted/50'
		)}
		ondragover={(event) => {
			event.preventDefault();
			dragging = true;
		}}
		ondragleave={() => (dragging = false)}
		ondrop={(event) => {
			event.preventDefault();
			dragging = false;
			add(event.dataTransfer?.files);
		}}
	>
		<Upload class="size-6" aria-hidden="true" />
		<span class="font-medium text-foreground">{m.upload_prompt()}</span>
		<span>{m.upload_formats()}</span>
		<input
			class="sr-only"
			type="file"
			multiple
			accept=".epub,.pdf,application/epub+zip,application/pdf"
			onchange={(event) => {
				add(event.currentTarget.files);
				event.currentTarget.value = '';
			}}
		/>
	</label>

	{#if queue.length > 0}
		<p class="flex items-center gap-2 text-sm text-muted-foreground" aria-live="polite">
			<LoaderCircle class="size-4 animate-spin" aria-hidden="true" />
			<span class="truncate">
				{m.uploading({ name: queue[0].file.name, remaining: queue.length })}
			</span>
		</p>
	{/if}

	{#each failed as upload (upload.key)}
		<Alert.Root variant="destructive" class="pr-12">
			<Alert.Title class="truncate">{upload.file.name}</Alert.Title>
			<Alert.Description class="whitespace-pre-line">{upload.error}</Alert.Description>
			<Alert.Action>
				<Button
					variant="ghost"
					size="icon-xs"
					aria-label={m.dismiss()}
					onclick={() => (failed = failed.filter((other) => other.key !== upload.key))}
				>
					<X />
				</Button>
			</Alert.Action>
		</Alert.Root>
	{/each}
</div>
