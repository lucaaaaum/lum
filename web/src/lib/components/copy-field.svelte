<!-- @component A text shown to be taken elsewhere, with the button that copies it. -->
<script lang="ts">
	import { Check, Copy } from '@lucide/svelte';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import { m } from '#lib/paraglide/messages.js';

	let { id, label, value }: { id: string; label: string; value: string } = $props();

	let copied = $state(false);

	async function copy() {
		await navigator.clipboard.writeText(value);
		copied = true;
	}
</script>

<div class="grid gap-2">
	<Label for={id}>{label}</Label>
	<div class="flex gap-2">
		<Input
			{id}
			{value}
			readonly
			class="font-mono text-xs"
			onfocus={(event) => event.currentTarget.select()}
		/>
		<!-- A page served over plain HTTP from another computer has no clipboard:
		the text is then selected in the field and copied by hand. -->
		{#if navigator.clipboard}
			<Button variant="outline" onclick={copy} aria-label={m.copy_named({ name: label })}>
				{#if copied}<Check />{m.copied()}{:else}<Copy />{m.copy()}{/if}
			</Button>
		{/if}
	</div>
</div>
