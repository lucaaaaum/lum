<script lang="ts">
	import { createQueries } from '@tanstack/svelte-query';
	import { annotationCollectionQuery, annotationCollectionsQuery } from '#lib/api/queries.js';
	import SearchChoice from '#lib/components/search-choice.svelte';
	import { toggled } from '#lib/document-filters.js';
	import { m } from '#lib/paraglide/messages.js';

	let {
		documentId,
		chosen = $bindable()
	}: {
		documentId: string;
		/** The ids of the collections whose passages are shown; none shows them all. */
		chosen: string[];
	} = $props();

	const named = createQueries(() => ({ queries: chosen.map(annotationCollectionQuery) }));
</script>

<SearchChoice
	legend={m.collections_filter()}
	searchLabel={m.collections_search()}
	chosen={named.flatMap(({ data }) => (data ? [data] : []))}
	options={(search) =>
		annotationCollectionsQuery({ q: search || undefined, document_id: documentId })}
	ontoggle={(id) => (chosen = toggled(chosen, id) ?? [])}
/>
