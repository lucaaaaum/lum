<!-- @component A button's label that takes the same width in every theme, so a typeface never moves the buttons beside it (R21). -->
<script lang="ts">
	let { label }: { label: string } = $props();
</script>

<span class="same-width" data-label={label}>{label}</span>
