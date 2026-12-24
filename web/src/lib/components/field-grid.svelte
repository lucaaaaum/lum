<!-- @component Settings side by side where there is room. Each keeps its control against its own text, however wide the screen, so a screen magnifier shows both and no one follows an empty line from one to the other. -->
<script lang="ts">
	import type { Snippet } from 'svelte';

	let { children }: { children: Snippet } = $props();
</script>

<div class="@container">
	<div class="grid grid-cols-[minmax(0,1fr)] items-start gap-x-12 gap-y-7 @2xl:grid-cols-2">
		{@render children()}
	</div>
</div>
