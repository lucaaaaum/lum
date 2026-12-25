<script lang="ts">
	import DialogField from '#lib/components/dialog-field.svelte';
	import ThemeChoice from '#lib/components/theme-choice.svelte';
	import type { Theme } from '#lib/display.svelte.js';
	import { m } from '#lib/paraglide/messages.js';
	import { themeOptions } from '#lib/themes.js';

	let { value = $bindable(), id }: { value: Theme; id: string } = $props();

	let open = $state(false);
	const label = $derived(themeOptions().find((theme) => theme.value === value)?.label);
</script>

<DialogField bind:open {id} label={m.theme()} wide>
	{#snippet chosen()}<span class="truncate">{label}</span>{/snippet}
	<ThemeChoice
		{value}
		explained
		onchoose={(theme) => {
			value = theme;
			open = false;
		}}
	/>
</DialogField>
