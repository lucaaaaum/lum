<script lang="ts">
	import { afterNavigate, goto, replaceState } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
	import { createQuery } from '@tanstack/svelte-query';
	import { ChevronLeft, ChevronRight, List, LoaderCircle, Type } from '@lucide/svelte';
	import { describe } from '#lib/api/errors.js';
	import {
		documentQuery,
		mySettingsQuery,
		publicationQuery,
		serverQuery
	} from '#lib/api/queries.js';
	import ChoiceField from '#lib/components/choice-field.svelte';
	import * as Alert from '#lib/components/ui/alert/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as Sheet from '#lib/components/ui/sheet/index.js';
	import { authorsOf, titleOf } from '#lib/documents.js';
	import { m } from '#lib/paraglide/messages.js';
	import { getLocale } from '#lib/paraglide/runtime.js';
	import { Book, type Heading } from '#lib/reader/book.js';
	import { chooseFlow, readerFlow } from '#lib/reader/flow.svelte.js';
	import Reader, { type Flow, type Place } from '#lib/reader/reader.svelte';

	const server = createQuery(serverQuery);
	const instance = $derived(server.data?.name ?? 'lum');

	const documentId = $derived(page.params.document_id ?? '');
	const document = createQuery(() => documentQuery(documentId));
	const publication = createQuery(() => publicationQuery(documentId));
	const settings = createQuery(mySettingsQuery);
	const book = $derived(publication.data ? new Book(documentId, publication.data) : undefined);
	const title = $derived(document.data ? titleOf(document.data) : '');
	const authors = $derived(document.data ? authorsOf(document.data) : '');

	// Where the reader opens: the place kept in the address, so a reload
	// returns to it.
	const start = {
		unitId: page.url.searchParams.get('unit') ?? undefined,
		at: Number(page.url.searchParams.get('at') ?? Number.NaN)
	};

	let reader: Reader | undefined = $state();
	let place = $state<Place | undefined>();
	let failure = $state<unknown>();
	let contentsOpen = $state(false);

	// Leaving the reader takes it out of the history, so the browser's back
	// button then leads where the document was opened from, never into the
	// reader again.
	const documentPage = $derived(
		resolve('/(app)/documents/[document_id]', { document_id: documentId })
	);
	let openedFromDocument = $state<boolean | undefined>();
	afterNavigate(({ from }) => {
		openedFromDocument ??=
			from?.route.id === '/(app)/documents/[document_id]' &&
			from.params?.document_id === documentId;
	});

	function leave(event: MouseEvent) {
		if (event.metaKey || event.ctrlKey || event.shiftKey || event.button !== 0) {
			return;
		}
		event.preventDefault();
		if (openedFromDocument) {
			history.back();
		} else {
			goto(documentPage, { replaceState: true });
		}
	}

	const progress = $derived(book && place ? book.progress(place.index, place.end) : 0);
	const heading = $derived(book && place ? book.headingAt(place.index) : undefined);
	const percent = $derived(
		new Intl.NumberFormat(getLocale(), { style: 'percent', maximumFractionDigits: 0 }).format(
			progress
		)
	);

	function placed(reached: Place) {
		place = reached;
		const url = new URL(page.url.href);
		url.searchParams.set('unit', reached.unitId);
		url.searchParams.set('at', reached.at.toFixed(4));
		replaceState(url, page.state);
	}

	let flow = $state<Flow>(readerFlow.value);
	$effect(() => chooseFlow(flow));

	const flowOptions = $derived([
		{ value: 'paged' as const, label: m.reader_paged(), hint: m.reader_paged_hint() },
		{ value: 'scrolled' as const, label: m.reader_scrolled(), hint: m.reader_scrolled_hint() }
	]);

	function open(heading: Heading) {
		if (heading.unit_id) {
			reader?.goTo(heading.unit_id, heading.fragment ?? '');
			contentsOpen = false;
		}
	}

	function pressed(event: KeyboardEvent) {
		const target = event.target as HTMLElement | null;
		if (contentsOpen || target?.closest('input, textarea, [role="dialog"]')) {
			return;
		}
		if (event.key === 'ArrowRight' || event.key === 'PageDown') {
			event.preventDefault();
			reader?.next();
		} else if (event.key === 'ArrowLeft' || event.key === 'PageUp') {
			event.preventDefault();
			reader?.previous();
		}
	}
</script>

<svelte:head>
	<title>{title || m.documents()} · {instance}</title>
</svelte:head>

<svelte:window onkeydown={pressed} />

{#snippet contents(headings: Heading[])}
	<ol class="grid gap-1">
		{#each headings as entry, i (i)}
			<li>
				{#if entry.unit_id}
					<button
						class={[
							'w-full rounded-md px-2 py-1.5 text-left hover:bg-accent',
							entry === heading && 'font-medium'
						]}
						aria-current={entry === heading ? 'location' : undefined}
						onclick={() => open(entry)}
					>
						{entry.title}
					</button>
				{:else}
					<span class="block px-2 py-1.5 text-muted-foreground">{entry.title}</span>
				{/if}
				{#if entry.children?.length}
					<div class="ps-4">{@render contents(entry.children)}</div>
				{/if}
			</li>
		{/each}
	</ol>
{/snippet}

<div class="flex h-svh flex-col bg-[#f8f2e6] text-[#221e19]">
	<header class="flex h-14 shrink-0 items-center gap-2 border-b border-black/10 px-2 sm:px-4">
		<Button
			variant="ghost"
			size="icon"
			href={documentPage}
			onclick={leave}
			aria-label={m.reader_back()}
		>
			<ChevronLeft />
		</Button>
		<div class="min-w-0 flex-1 truncate text-sm">
			<span class="font-medium">{title}</span>
			{#if authors}<span class="text-black/60"> · {authors}</span>{/if}
		</div>

		<Sheet.Root bind:open={contentsOpen}>
			<Sheet.Trigger>
				{#snippet child({ props })}
					<Button {...props} variant="ghost" size="icon" aria-label={m.reader_contents()}>
						<List />
					</Button>
				{/snippet}
			</Sheet.Trigger>
			<Sheet.Content side="left" class="overflow-y-auto">
				<Sheet.Header>
					<Sheet.Title>{m.reader_contents()}</Sheet.Title>
				</Sheet.Header>
				<nav class="px-2 pb-4 text-sm" aria-label={m.reader_contents()}>
					{#if publication.data?.table_of_contents?.length}
						{@render contents(publication.data.table_of_contents)}
					{:else}
						<p class="px-2 text-muted-foreground">{m.reader_contents_empty()}</p>
					{/if}
				</nav>
			</Sheet.Content>
		</Sheet.Root>

		<Sheet.Root>
			<Sheet.Trigger>
				{#snippet child({ props })}
					<Button {...props} variant="ghost" size="icon" aria-label={m.reader_settings()}>
						<Type />
					</Button>
				{/snippet}
			</Sheet.Trigger>
			<Sheet.Content side="right">
				<Sheet.Header>
					<Sheet.Title>{m.reader_settings()}</Sheet.Title>
				</Sheet.Header>
				<div class="px-4">
					<ChoiceField
						bind:value={flow}
						name="flow"
						legend={m.reader_flow()}
						options={flowOptions}
					/>
				</div>
			</Sheet.Content>
		</Sheet.Root>
	</header>

	<main class="relative min-h-0 flex-1">
		{#if publication.error || document.error}
			<div class="mx-auto max-w-xl p-4">
				<Alert.Root variant="destructive">
					<Alert.Description>
						{describe(publication.error ?? document.error, instance, {
							404: m.reader_not_readable(),
							422: m.reader_unreadable()
						})}
					</Alert.Description>
				</Alert.Root>
			</div>
		{:else if failure || settings.error}
			<div class="mx-auto max-w-xl p-4">
				<Alert.Root variant="destructive">
					<Alert.Description>{describe(failure ?? settings.error, instance)}</Alert.Description>
				</Alert.Root>
			</div>
		{:else if book && settings.data}
			<Reader
				bind:this={reader}
				{book}
				{flow}
				ahead={settings.data.reader_fetch_ahead}
				behind={settings.data.reader_fetch_behind}
				start={{ unitId: start.unitId, at: Number.isNaN(start.at) ? undefined : start.at }}
				title={m.reader_frame_title({ title })}
				onplace={placed}
				onerror={(error) => (failure = error)}
			/>
			{#if !place}
				<div class="absolute inset-0 grid place-items-center bg-[#f8f2e6]" role="status">
					<span class="flex items-center gap-2 text-sm text-black/60">
						<LoaderCircle class="size-4 animate-spin" aria-hidden="true" />{m.reader_loading()}
					</span>
				</div>
			{/if}
		{:else}
			<div class="grid h-full place-items-center" role="status">
				<span class="flex items-center gap-2 text-sm text-black/60">
					<LoaderCircle class="size-4 animate-spin" aria-hidden="true" />{m.reader_loading()}
				</span>
			</div>
		{/if}
	</main>

	<footer class="flex h-12 shrink-0 items-center gap-2 border-t border-black/10 px-2 sm:px-4">
		<Button
			variant="ghost"
			size="icon"
			onclick={() => reader?.previous()}
			aria-label={m.reader_previous_page()}
		>
			<ChevronLeft />
		</Button>
		<span class="min-w-0 flex-1 truncate text-sm text-black/70">{heading?.title ?? ''}</span>
		<div
			class="h-1.5 w-24 overflow-hidden rounded-full bg-black/10 sm:w-48"
			role="progressbar"
			aria-label={m.reader_progress()}
			aria-valuemin={0}
			aria-valuemax={100}
			aria-valuenow={Math.round(progress * 100)}
		>
			<div class="h-full bg-black/60" style:width="{progress * 100}%"></div>
		</div>
		<span class="w-10 text-right text-sm text-black/70 tabular-nums">{percent}</span>
		<Button
			variant="ghost"
			size="icon"
			onclick={() => reader?.next()}
			aria-label={m.reader_next_page()}
		>
			<ChevronRight />
		</Button>
	</footer>
</div>
