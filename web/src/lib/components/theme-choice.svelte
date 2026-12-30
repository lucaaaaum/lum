<!-- @component The themes, each shown as it looks; pressing one chooses it. -->
<script lang="ts">
	import { Check } from '@lucide/svelte';
	import ThemePreview from '#lib/components/theme-preview.svelte';
	import { display, type Theme } from '#lib/display.svelte.js';
	import { m } from '#lib/paraglide/messages.js';
	import { themeOptions } from '#lib/themes.js';

	let {
		value,
		explained = false,
		onchoose
	}: {
		value: Theme;
		/** Whether each theme also says what it is like, where there is room. */
		explained?: boolean;
		onchoose: (theme: Theme) => void;
	} = $props();
</script>

<div role="group" aria-label={m.theme()} class="grid grid-cols-2 gap-3">
	{#each themeOptions() as theme (theme.value)}
		<button
			type="button"
			data-slot="theme-option"
			class="grid content-start gap-1.5 rounded-lg border p-2 text-left text-sm hover:bg-accent aria-pressed:border-foreground aria-pressed:ring-1 aria-pressed:ring-foreground"
			aria-pressed={value === theme.value}
			onclick={() => onchoose(theme.value)}
		>
			<ThemePreview theme={theme.value} dark={display.dark} />
			<span class="flex items-start gap-1 font-medium">
				<span class="min-w-0 flex-1">{theme.label}</span>
				{#if value === theme.value}<Check class="mt-0.5 size-4 shrink-0" aria-hidden="true" />{/if}
			</span>
			{#if explained}<span class="text-xs text-muted-foreground">{theme.hint}</span>{/if}
		</button>
	{/each}
</div>
