<!-- @component The programs the user lets act for them, such as an AI assistant, each through a token of its own. -->
<script lang="ts">
	import { createQuery } from '@tanstack/svelte-query';
	import { Plus } from '@lucide/svelte';
	import { describe } from '#lib/api/errors.js';
	import { personalTokensPerPage, personalTokensQuery, serverQuery } from '#lib/api/queries.js';
	import Pagination from '#lib/components/pagination.svelte';
	import Panel from '#lib/components/panel.svelte';
	import PersonalTokenForm from '#lib/components/personal-token-form.svelte';
	import PersonalTokenRow from '#lib/components/personal-token-row.svelte';
	import SteadyLabel from '#lib/components/steady-label.svelte';
	import * as Alert from '#lib/components/ui/alert/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { m } from '#lib/paraglide/messages.js';

	const server = createQuery(serverQuery);
	const instance = $derived(server.data?.name ?? 'lum');

	let page = $state(0);
	const tokens = createQuery(() => personalTokensQuery(page));
	const pages = $derived(Math.ceil((tokens.data?.total_count ?? 0) / personalTokensPerPage));

	let creating = $state(false);
</script>

<Panel title={m.personal_tokens()} description={m.personal_tokens_description({ instance })}>
	{#if tokens.error}
		<Alert.Root variant="destructive">
			<Alert.Description>{describe(tokens.error, instance)}</Alert.Description>
		</Alert.Root>
	{:else if tokens.data && tokens.data.total_count > 0}
		<div class="grid gap-3">
			<ul class="divide-y">
				{#each tokens.data.items as token (token.id)}
					<PersonalTokenRow {token} />
				{/each}
			</ul>
			<Pagination bind:page {pages} />
		</div>
	{/if}
	<div>
		<Button variant="outline" onclick={() => (creating = true)}>
			<Plus aria-hidden="true" /><SteadyLabel label={m.personal_token_new()} />
		</Button>
	</div>
</Panel>

<PersonalTokenForm bind:open={creating} />
