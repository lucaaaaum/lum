<script lang="ts">
	import { Upload } from '@lucide/svelte';
	import { m } from '#lib/paraglide/messages.js';

	let { onfiles }: { onfiles: (files: FileList) => void } = $props();

	// Each element the pointer crosses fires its dragenter before the previous
	// one's dragleave, so only a count of entered elements tells whether the
	// drag is still over the page.
	let depth = $state(0);

	function carriesFiles(event: DragEvent): boolean {
		return event.dataTransfer?.types.includes('Files') ?? false;
	}
</script>

<svelte:window
	ondragenter={(event) => {
		if (carriesFiles(event)) {
			event.preventDefault();
			depth++;
		}
	}}
	ondragover={(event) => {
		if (carriesFiles(event) && event.dataTransfer) {
			event.preventDefault();
			event.dataTransfer.dropEffect = 'copy';
		}
	}}
	ondragleave={(event) => {
		if (carriesFiles(event)) {
			depth = Math.max(0, depth - 1);
		}
	}}
	ondrop={(event) => {
		if (carriesFiles(event) && event.dataTransfer) {
			event.preventDefault();
			depth = 0;
			onfiles(event.dataTransfer.files);
		}
	}}
	onkeydown={(event) => {
		if (event.key === 'Escape') {
			depth = 0;
		}
	}}
/>

{#if depth > 0}
	<div
		class="pointer-events-none fixed inset-0 z-50 bg-background/80 p-4 backdrop-blur-sm opaque:bg-background"
		aria-hidden="true"
	>
		<div
			class="flex size-full flex-col items-center justify-center gap-3 rounded-xl border-2 border-dashed border-primary text-center"
		>
			<Upload class="size-10 text-primary" />
			<p class="text-lg font-medium">{m.drop_to_upload()}</p>
		</div>
	</div>
{/if}
