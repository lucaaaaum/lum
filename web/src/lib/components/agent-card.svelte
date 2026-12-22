<script lang="ts">
	import { createQuery } from '@tanstack/svelte-query';
	import { agentProfileQuery, agentQuery } from '#lib/api/queries.js';
	import { lifespanOf, summaryOf, textIn } from '#lib/agents.js';
	import { m } from '#lib/paraglide/messages.js';
	import AgentPortrait from './agent-portrait.svelte';

	let {
		agent,
		id
	}: {
		agent: { id: string; name: string };
		/** The id the author's link points to with aria-describedby. */
		id: string;
	} = $props();

	// The summaries embedded in documents carry no dates; the agent's record,
	// cached once fetched, has them.
	const record = createQuery(() => agentQuery(agent.id));
	const profile = createQuery(() => agentProfileQuery(agent.id));
	const biography = $derived(textIn(profile.data?.biographies));
	const lifespan = $derived(record.data ? lifespanOf(record.data) : '');
</script>

<div {id} class="flex w-72 max-w-full gap-3">
	<AgentPortrait
		agentId={agent.id}
		name={agent.name}
		hasPortrait={!!profile.data?.portrait}
		class="w-16"
	/>
	<div class="grid min-w-0 content-start gap-1">
		<p class="font-medium break-words">
			{agent.name}
			{#if lifespan}
				<span class="font-normal text-muted-foreground">({lifespan})</span>
			{/if}
		</p>
		{#if biography}
			<p class="text-xs leading-relaxed text-muted-foreground">
				{summaryOf(biography.text)}
			</p>
			<p class="text-[0.7rem] text-muted-foreground">
				{m.agent_source()}: {biography.credit.source_name}
			</p>
		{:else if profile.data?.status === 'pending' || profile.isPending}
			<p class="text-xs text-muted-foreground">{m.agent_profile_pending()}</p>
		{/if}
	</div>
</div>
