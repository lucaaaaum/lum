<script lang="ts">
	import { Label } from '#lib/components/ui/label/index.js';
	import { Switch } from '#lib/components/ui/switch/index.js';

	let {
		checked = $bindable(),
		id,
		label,
		hint,
		disabled = false
	}: { checked: boolean; id: string; label: string; hint?: string; disabled?: boolean } = $props();
</script>

<div class="flex items-start gap-3">
	<Switch {id} bind:checked class="mt-0.5" {disabled} />
	<div class="grid gap-1">
		<Label for={id}>{label}</Label>
		{#if hint}
			<p class="text-sm text-muted-foreground">{hint}</p>
		{/if}
	</div>
</div>
