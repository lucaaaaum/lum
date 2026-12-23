<script lang="ts">
	import { announced } from '#lib/announcer.svelte.js';
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
	import { createQuery } from '@tanstack/svelte-query';
	import { ChevronLeft, LibraryBig } from '@lucide/svelte';
	import { describe } from '#lib/api/errors.js';
	import { agentProfileQuery, agentQuery, agentWorksQuery, serverQuery } from '#lib/api/queries.js';
	import { type Credit, identifierLinks, lifespanOf, textIn } from '#lib/agents.js';
	import AgentPortrait from '#lib/components/agent-portrait.svelte';
	import * as Alert from '#lib/components/ui/alert/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { searchOf } from '#lib/document-filters.js';
	import { m } from '#lib/paraglide/messages.js';

	const server = createQuery(serverQuery);
	const instance = $derived(server.data?.name ?? 'lum');

	const agentId = $derived(page.params.agent_id ?? '');
	const agent = createQuery(() => agentQuery(agentId));
	const profile = createQuery(() => ({ ...agentProfileQuery(agentId), enabled: agent.isSuccess }));
	const works = createQuery(() => ({ ...agentWorksQuery(agentId), enabled: agent.isSuccess }));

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

<div class="grid gap-6">
	<a
		href={resolve('/(app)/documents')}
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
		<header class="flex flex-col gap-4 sm:flex-row sm:items-end sm:gap-6">
			<figure class="grid w-32 shrink-0 gap-1 sm:w-40">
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
			<div class="grid min-w-0 gap-1">
				<h1 class="text-2xl font-semibold break-words">{shown.name}</h1>
				{#if shown.fuller_name && shown.fuller_name !== shown.name}
					<p class="break-words text-muted-foreground">{shown.fuller_name}</p>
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
			</div>
		</header>

		<p class="text-sm text-muted-foreground" {@attach announced()}>
			{#if profile.data?.status === 'pending'}
				{m.agent_profile_pending()}
			{:else if profile.data?.status === 'not_found' && !shown.description}
				{m.agent_profile_not_found()}
			{:else if profile.data?.status === 'off' && !shown.description}
				{m.agent_profile_off()}
			{/if}
		</p>

		{#if shown.description || biography}
			<section class="grid max-w-prose gap-2" aria-labelledby="biography">
				<h2 id="biography" class="text-lg font-medium">{m.agent_biography()}</h2>
				{#if shown.description}
					{#each paragraphsOf(shown.description) as paragraph, index (index)}
						<p class="leading-relaxed">{paragraph}</p>
					{/each}
				{:else if biography}
					<div class="grid gap-2" lang={biography.language}>
						{#each paragraphsOf(biography.text) as paragraph, index (index)}
							<p class="leading-relaxed">{paragraph}</p>
						{/each}
					</div>
					<p class="text-xs text-muted-foreground">{@render credit(biography.credit)}</p>
				{/if}
			</section>
		{/if}

		{#if quote}
			<section class="grid max-w-prose gap-2" aria-labelledby="quote">
				<h2 id="quote" class="text-lg font-medium">{m.agent_quote()}</h2>
				<figure class="grid gap-2">
					<blockquote
						class="border-l-2 border-primary/40 pl-4 font-serif text-lg leading-relaxed italic"
						lang={quote.language}
					>
						<p>{quote.text}</p>
					</blockquote>
					<figcaption class="text-xs text-muted-foreground">
						— {shown.name} · {@render credit(quote.credit)}
					</figcaption>
				</figure>
			</section>
		{/if}

		<section class="grid gap-3" aria-labelledby="works">
			<h2 id="works" class="text-lg font-medium">{m.agent_works()}</h2>
			{#if works.data?.items?.length}
				<ul class="grid gap-1">
					{#each works.data.items as work (work.id)}
						<li class="break-words">{work.title}</li>
					{/each}
				</ul>
			{:else if works.isSuccess}
				<p class="text-sm text-muted-foreground">{m.agent_no_works()}</p>
			{/if}
			<div>
				<Button
					variant="outline"
					href="{resolve('/(app)/documents')}?{searchOf({ author_id: [shown.id] })}"
				>
					<LibraryBig />{m.agent_documents()}
				</Button>
			</div>
		</section>
	{/if}
</div>
