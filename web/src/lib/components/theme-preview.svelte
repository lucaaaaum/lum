<!-- @component A screen of lum in small, drawn in a theme's own colors, typefaces and materials (themes/preview.css), so it is seen before it is chosen (DESIGN.md R13). -->
<script lang="ts">
	import type { Theme } from '#lib/display.svelte.js';

	let { theme, dark }: { theme: Theme; dark: boolean } = $props();

	const cloths = ['#7a3b2e', '#2f4a6b', '#4d5a34', '#6b4a7a'];
</script>

<span class={['theme-preview', dark && 'dark']} data-theme={theme} aria-hidden="true">
	<span class="preview-bar">
		<span class="preview-name">lum</span>
		<span class="preview-tab"></span>
		<span class="preview-tab"></span>
	</span>
	<span class="preview-page">
		<span class="preview-title">Aa</span>
		<span class="preview-action"></span>
		<span class="preview-books">
			{#each cloths as cloth (cloth)}
				<span class="preview-book" style:--cloth={cloth}></span>
			{/each}
		</span>
		<span class="preview-shelf"></span>
		<span class="preview-card"><span></span><span></span></span>
	</span>
</span>
