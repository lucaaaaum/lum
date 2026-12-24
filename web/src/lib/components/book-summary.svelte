<!-- @component What the book is about, as its file or an external catalog tells it. A long text is cut until the reader asks for the rest. -->
<script lang="ts">
	import SteadyLabel from '#lib/components/steady-label.svelte';
	import { Button } from '#lib/components/ui/button/index.js';
	import type { Document } from '#lib/documents.js';
	import { watchCut } from '#lib/overflow.js';
	import { m } from '#lib/paraglide/messages.js';

	let { summary }: { summary: NonNullable<Document['summaries']>[number] } = $props();

	const id = $props.id();
	const sources: Record<string, () => string> = {
		file: m.summary_source_file,
		openlibrary: m.summary_source_openlibrary
	};
	const source = $derived(sources[summary.source ?? '']?.());

	let whole = $state(false);
	let cut = $state(false);

	// The lines a cut text shows are few, so none is left blank between paragraphs.
	const shown = $derived(cut && !whole ? summary.text.replace(/\n\s*\n/g, '\n') : summary.text);
</script>

<section class="grid justify-items-start gap-1.5" aria-label={m.summary()}>
	<p
		{id}
		class={[
			'max-w-[40rem] leading-relaxed break-words whitespace-pre-line',
			!whole && 'line-clamp-5'
		]}
		{@attach watchCut((now) => (cut = whole ? cut : now))}
	>
		{shown}
	</p>
	<div class="flex flex-wrap items-center gap-x-4 gap-y-1 text-sm text-muted-foreground">
		{#if cut}
			<Button
				variant="link"
				class="h-auto p-0 font-semibold text-foreground"
				aria-expanded={whole}
				aria-controls={id}
				onclick={() => (whole = !whole)}
			>
				<SteadyLabel label={whole ? m.read_less() : m.read_more()} />
			</Button>
		{/if}
		{#if source}<span>{source}</span>{/if}
	</div>
</section>
