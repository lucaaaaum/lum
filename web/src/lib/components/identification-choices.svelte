<!-- @component Searches an external catalog for a document's book: first the work, then the edition, a page at a time. -->
<script lang="ts">
	import { tick, untrack } from 'svelte';
	import { createMutation, createQuery, keepPreviousData } from '@tanstack/svelte-query';
	import { ChevronLeft, ExternalLink, LoaderCircle, Search } from '@lucide/svelte';
	import { announced } from '#lib/announcer.svelte.js';
	import { describe } from '#lib/api/errors.js';
	import { candidatesPerPage, candidatesQuery, editionsQuery } from '#lib/api/queries.js';
	import Pagination from '#lib/components/pagination.svelte';
	import SteadyLabel from '#lib/components/steady-label.svelte';
	import * as Alert from '#lib/components/ui/alert/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import { type Document, namesOf } from '#lib/documents.js';
	import {
		type Candidate,
		editionDetails,
		firstSearchFor,
		identifyDocument
	} from '#lib/identification.js';
	import { m } from '#lib/paraglide/messages.js';

	let {
		document,
		instance,
		onidentified
	}: { document: Document; instance: string; onidentified: (saved: Document) => void } = $props();

	const id = $props.id();
	const documentId = untrack(() => document.id);
	let typed = $state(untrack(() => firstSearchFor(document)));
	// The search leaves the server for another site, so it goes out only when
	// asked for, never as the user types.
	let searched = $state('');
	let work = $state<Candidate>();
	let worksPage = $state(0);
	let editionsPage = $state(0);
	let editionsHeading = $state<HTMLElement>();
	let list = $state<HTMLElement>();

	const works = createQuery(() => ({
		...candidatesQuery(documentId, searched, worksPage),
		enabled: searched !== '',
		placeholderData: keepPreviousData
	}));
	const editions = createQuery(() => ({
		...editionsQuery(documentId, work, editionsPage),
		enabled: work !== undefined
	}));
	const results = $derived(work ? editions : works);
	const total = $derived(results.data?.total_count ?? 0);

	const identify = createMutation(() => ({
		mutationFn: (candidate: Candidate) => identifyDocument(documentId, candidate),
		onSuccess: onidentified
	}));

	const messages = $derived({
		403: m.identify_refused(),
		404: m.document_not_found(),
		409: m.identify_no_source({ instance }),
		502: m.identify_source_failed()
	});

	function search() {
		work = undefined;
		worksPage = 0;
		searched = typed.trim();
		identify.reset();
	}

	async function choose(candidate: Candidate) {
		if (candidate.kind === 'edition') {
			if (!identify.isPending) {
				identify.mutate(candidate);
			}
			return;
		}
		identify.reset();
		editionsPage = 0;
		work = candidate;
		await tick();
		editionsHeading?.focus();
	}

	async function backToWorks() {
		const left = work?.id;
		work = undefined;
		identify.reset();
		await tick();
		list?.querySelector<HTMLElement>(`[data-candidate="${left}"]`)?.focus();
	}
</script>

<form
	class="grid gap-2"
	onsubmit={(event) => {
		event.preventDefault();
		search();
	}}
>
	<Label for={id}>{m.identify_search()}</Label>
	<div class="flex gap-2">
		<Input {id} type="search" bind:value={typed} maxlength={200} required class="min-w-0 flex-1" />
		<Button type="submit"><Search aria-hidden="true" /><SteadyLabel label={m.search()} /></Button>
	</div>
</form>

{#if work}
	<div class="grid justify-items-start gap-2">
		<Button variant="ghost" size="sm" class="-ms-2" onclick={backToWorks}>
			<ChevronLeft aria-hidden="true" /><SteadyLabel label={m.identify_back()} />
		</Button>
		<h3 bind:this={editionsHeading} tabindex="-1" class="text-base font-medium break-words">
			{m.identify_editions({ title: work.title })}
		</h3>
		<Button
			variant="outline"
			size="sm"
			onclick={() => work && !identify.isPending && identify.mutate(work)}
		>
			<SteadyLabel label={m.identify_any_edition()} />
		</Button>
	</div>
{/if}

{#if identify.error || results.error}
	<Alert.Root variant="destructive">
		<Alert.Description class="whitespace-pre-line">
			{describe(identify.error ?? results.error, instance, messages)}
		</Alert.Description>
	</Alert.Root>
{/if}

{#if identify.isPending || results.isLoading}
	<p class="flex items-center gap-2 text-sm text-muted-foreground" {@attach announced()}>
		<LoaderCircle class="size-4 motion-safe:animate-spin" aria-hidden="true" />
		{identify.isPending ? m.identifying() : m.identify_searching()}
	</p>
{:else if results.data && total === 0}
	<p class="py-4 text-center text-sm text-muted-foreground" {@attach announced()}>
		{m.identify_nothing()}
	</p>
{:else if results.data}
	{#if !work}
		<p class="sr-only" {@attach announced()}>{m.identify_found({ count: total })}</p>
	{/if}
	<ul
		bind:this={list}
		class="-mx-2 grid min-h-0 gap-1 overflow-y-auto px-2 py-1"
		aria-label={work ? m.identify_editions({ title: work.title }) : m.identify_results()}
	>
		{#each results.data.items ?? [] as candidate (candidate.id)}
			<li class="flex items-center gap-1">
				<button
					type="button"
					data-candidate={candidate.id}
					class="grid min-w-0 flex-1 gap-0.5 rounded-md p-2 text-left transition-colors hover:bg-muted/60"
					onclick={() => choose(candidate)}
				>
					<span class="text-sm font-medium break-words">
						{candidate.title || m.untitled()}{candidate.subtitle ? `: ${candidate.subtitle}` : ''}
					</span>
					{#if candidate.authors?.length}
						<span class="text-sm break-words">{namesOf(candidate.authors)}</span>
					{/if}
					<span class="text-xs break-words text-muted-foreground">
						{#if candidate.kind === 'work'}
							{[
								candidate.date && m.identify_first_published({ date: candidate.date }),
								candidate.edition_count
									? m.identify_edition_count({ count: candidate.edition_count })
									: m.identify_see_editions()
							]
								.filter(Boolean)
								.join(' · ')}
						{:else}
							{editionDetails(candidate) || m.identify_no_details()}
						{/if}
					</span>
				</button>
				<Button
					variant="ghost"
					size="icon"
					href={candidate.url}
					target="_blank"
					rel="external noreferrer"
					aria-label={m.identify_open_source({ title: candidate.title })}
				>
					<ExternalLink aria-hidden="true" />
				</Button>
			</li>
		{/each}
	</ul>
	{#if work}
		<Pagination bind:page={editionsPage} pages={Math.ceil(total / candidatesPerPage)} />
	{:else}
		<Pagination bind:page={worksPage} pages={Math.ceil(total / candidatesPerPage)} />
	{/if}
{/if}
