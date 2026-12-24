<!-- @component A text that takes as many lines in every theme, so a typeface that breaks it elsewhere never moves what comes after it (R21). Given the texts it may change to, it takes the room of the longest, so choosing another moves nothing either. -->
<script lang="ts">
	let { text = '', among = [] }: { text?: string; among?: string[] } = $props();
</script>

<span class="same-height" data-text={text}>
	<span>{text}</span>
	{#each among as other, index (index)}
		<span class="same-height" data-text={other} aria-hidden="true"></span>
	{/each}
</span>
