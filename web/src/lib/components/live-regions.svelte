<script lang="ts">
	import { regions } from '#lib/announcer.svelte.js';
</script>

<div class="sr-only" aria-live="polite" aria-atomic="true">{regions.polite}</div>
<div class="sr-only" aria-live="assertive" aria-atomic="true">{regions.assertive}</div>
