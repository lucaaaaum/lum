<script lang="ts">
	let { color }: { color: string } = $props();
</script>

<span
	class="inline-block size-3 shrink-0 rounded-full border border-black/15"
	style:background-color={color}
	aria-hidden="true"
></span>
