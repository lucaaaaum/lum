<!-- @component Beside a setting saved as soon as it changes, tells which one was. -->
<script lang="ts">
	import { Check } from '@lucide/svelte';
	import { announced } from '#lib/announcer.svelte.js';
	import { m } from '#lib/paraglide/messages.js';
</script>

<span
	class="inline-flex items-center gap-1 text-sm leading-none text-muted-foreground"
	{@attach announced()}
>
	<Check class="size-3.5" aria-hidden="true" />{m.saved()}
</span>
