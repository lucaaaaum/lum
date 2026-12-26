<script lang="ts">
	import SteadyText from '#lib/components/steady-text.svelte';
	import SteadyLabel from '#lib/components/steady-label.svelte';
	import { announced } from '#lib/announcer.svelte.js';
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
	import { createQuery } from '@tanstack/svelte-query';
	import { ChevronLeft, LibraryBig } from '@lucide/svelte';
	import { describe } from '#lib/api/errors.js';
	import {
		agentProfileQuery,
		agentQuery,
		documentsPerPage,
		documentsQuery,
		serverQuery
	} from '#lib/api/queries.js';
	import { type Credit, identifierLinks, lifespanOf, textIn } from '#lib/agents.js';
	import AgentPortrait from '#lib/components/agent-portrait.svelte';
	import DocumentGrid from '#lib/components/document-grid.svelte';
	import Pagination from '#lib/components/pagination.svelte';
	import Panel from '#lib/components/panel.svelte';
	import * as Alert from '#lib/components/ui/alert/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { documentsHref } from '#lib/document-filters.js';
	import { m } from '#lib/paraglide/messages.js';

	const server = createQuery(serverQuery);
	const instance = $derived(server.data?.name ?? 'lum');

	const agentId = $derived(page.params.agent_id ?? '');
	const agent = createQuery(() => agentQuery(agentId));
	const profile = createQuery(() => ({ ...agentProfileQuery(agentId), enabled: agent.isSuccess }));
	// The author's books stand on the library's shelves here as they do in the
	// list, a page at a time (R102).
	let booksPage = $state(0);
	$effect(() => {
		agentId;
		booksPage = 0;
	});
	const books = createQuery(() => ({
		...documentsQuery(booksPage, { author_id: [agentId] }),
		enabled: agent.isSuccess
	}));
	const total = $derived(books.data?.total_count ?? 0);
	const pages = $derived(Math.max(1, Math.ceil(total / documentsPerPage)));

	const biography = $derived(textIn(profile.data?.biographies));
	const quote = $derived(textIn(profile.data?.quotes));

	function paragraphsOf(text: string) {
		return text.split(/\n+/).filter((paragraph) => paragraph.trim());
	}
</script>

<svelte:head>
	<title>{agent.data?.name ?? m.agent_biography()} · {instance}</title>
</svelte:head>

{#snippet credit(credit: Credit)}
	<span>
		{m.agent_source()}:
		{#if credit.source_url}
			<a
				href={credit.source_url}
				target="_blank"
				rel="noreferrer"
				class="underline underline-offset-2 hover:text-foreground"
			>
				{credit.source_name}
			</a>
		{:else}
			{credit.source_name}
		{/if}
		{#if credit.license}
			·
			{#if credit.license_url}
				<a
					href={credit.license_url}
					target="_blank"
					rel="noreferrer"
					class="underline underline-offset-2 hover:text-foreground"
				>
					{credit.license}
				</a>
			{:else}
				{credit.license}
			{/if}
		{/if}
	</span>
{/snippet}

<div class="grid grid-cols-1 gap-6">
	<a
		href={resolve('/(app)/documents')}
		data-slot="plate"
		class="flex w-fit items-center gap-1 text-sm text-muted-foreground hover:text-foreground"
	>
		<ChevronLeft class="size-4" aria-hidden="true" />{m.documents()}
	</a>

	{#if agent.error}
		<Alert.Root variant="destructive">
			<Alert.Description>
				{describe(agent.error, instance, { 404: m.agent_not_found() })}
			</Alert.Description>
		</Alert.Root>
	{:else if agent.data}
		{@const shown = agent.data}
		{@const portrait = profile.data?.portrait}
		<Panel>
			<div
				class="grid grid-cols-[auto_minmax(0,1fr)] gap-x-4 gap-y-6 sm:grid-rows-[auto_1fr] sm:gap-x-8"
			>
				<figure class="grid w-28 gap-1 self-start sm:row-span-2 sm:w-48">
					<AgentPortrait agentId={shown.id} name={shown.name} hasPortrait={!!portrait} />
					{#if portrait}
						<figcaption class="text-[0.7rem] leading-snug text-muted-foreground">
							{#if portrait.credit.creator}
								{m.agent_portrait_credit({ creator: portrait.credit.creator })} ·
							{/if}
							{@render credit(portrait.credit)}
						</figcaption>
					{/if}
				</figure>

				<header class="grid min-w-0 content-start gap-1">
					<h1 class="text-2xl font-semibold break-words">{shown.name}</h1>
					{#if shown.fuller_name && shown.fuller_name !== shown.name}
						<p class="text-lg break-words text-muted-foreground">{shown.fuller_name}</p>
					{/if}
					{#if lifespanOf(shown)}
						<p class="text-muted-foreground">{lifespanOf(shown)}</p>
					{/if}
					{#if identifierLinks(shown.identifiers).length}
						<nav aria-label={m.agent_identifiers()} class="text-sm text-muted-foreground">
							<ul class="flex flex-wrap gap-x-3 gap-y-1">
								{#each identifierLinks(shown.identifiers) as link (link.href)}
									<li>
										<a
											href={link.href}
											target="_blank"
											rel="noreferrer"
											class="underline underline-offset-2 hover:text-foreground"
										>
											{link.name}
										</a>
									</li>
								{/each}
							</ul>
						</nav>
					{/if}
				</header>
				<div class="col-span-2 grid content-start gap-6 empty:hidden sm:col-span-1">
					<p class="text-sm text-muted-foreground empty:hidden" {@attach announced()}>
						{#if profile.data?.status === 'pending'}
							{m.agent_profile_pending()}
						{:else if profile.data?.status === 'not_found' && !shown.description}
							{m.agent_profile_not_found()}
						{:else if profile.data?.status === 'off' && !shown.description}
							{m.agent_profile_off()}
						{/if}
					</p>

					{#if shown.description || biography}
						<section class="grid gap-3" aria-labelledby="biography">
							<h2 id="biography" class="text-lg font-medium">{m.agent_biography()}</h2>
							<div class="grid max-w-[40rem] gap-2">
								{#if shown.description}
									{#each paragraphsOf(shown.description) as paragraph, index (index)}
										<p class="leading-relaxed"><SteadyText text={paragraph} /></p>
									{/each}
								{:else if biography}
									<div class="grid gap-2" lang={biography.language}>
										{#each paragraphsOf(biography.text) as paragraph, index (index)}
											<p class="leading-relaxed"><SteadyText text={paragraph} /></p>
										{/each}
									</div>
									<p class="text-xs text-muted-foreground">{@render credit(biography.credit)}</p>
								{/if}
							</div>
						</section>
					{/if}

					{#if quote}
						<section class="grid gap-3 border-t pt-6" aria-labelledby="quote">
							<h2 id="quote" class="text-lg font-medium">{m.agent_quote()}</h2>
							<figure class="grid max-w-[40rem] gap-2">
								<blockquote
									class="border-l-2 border-current/30 pl-4 font-serif text-lg leading-relaxed italic"
									lang={quote.language}
								>
									<p><SteadyText text={quote.text} /></p>
								</blockquote>
								<figcaption class="text-xs text-muted-foreground">
									— {shown.name} · {@render credit(quote.credit)}
								</figcaption>
							</figure>
						</section>
					{/if}
				</div>
			</div>
		</Panel>

		<section class="grid gap-4" aria-labelledby="works">
			<div class="flex flex-wrap items-center justify-between gap-3">
				<h2 id="works" data-slot="plate" class="text-lg font-medium">{m.agent_works()}</h2>
				{#if total > 0}
					<Button variant="outline" size="sm" href={documentsHref({ author_id: [shown.id] })}>
						<LibraryBig /><SteadyLabel label={m.agent_documents()} />
					</Button>
				{/if}
			</div>
			{#if books.error}
				<Alert.Root variant="destructive">
					<Alert.Description>{describe(books.error, instance)}</Alert.Description>
				</Alert.Root>
			{:else if books.data && total === 0}
				<p class="text-sm text-muted-foreground">{m.agent_no_works()}</p>
			{:else if books.data}
				<DocumentGrid documents={books.data.items ?? []} />
				<Pagination bind:page={booksPage} {pages} />
			{/if}
		</section>
	{/if}
</div>
