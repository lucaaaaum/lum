<script lang="ts">
	import SteadyLabel from '#lib/components/steady-label.svelte';
	import { Upload } from '@lucide/svelte';
	import { Button } from '#lib/components/ui/button/index.js';
	import { m } from '#lib/paraglide/messages.js';

	let { onfiles }: { onfiles: (files: FileList) => void } = $props();

	let input: HTMLInputElement;
</script>

<Button onclick={() => input.click()}>
	<Upload aria-hidden="true" /><SteadyLabel label={m.upload()} />
</Button>
<input
	bind:this={input}
	hidden
	type="file"
	multiple
	accept=".epub,.pdf,application/epub+zip,application/pdf"
	onchange={(event) => {
		if (event.currentTarget.files) {
			onfiles(event.currentTarget.files);
		}
		event.currentTarget.value = '';
	}}
/>
