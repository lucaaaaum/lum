<script lang="ts">
	import SteadyLabel from '#lib/components/steady-label.svelte';
	import { createMutation, createQuery } from '@tanstack/svelte-query';
	import { api, bodyOf } from '#lib/api/client.js';
	import { describe } from '#lib/api/errors.js';
	import { queryClient, readerProfilesQuery, serverQuery } from '#lib/api/queries.js';
	import type { components } from '#lib/api/schema.js';
	import Panel from '#lib/components/panel.svelte';
	import * as Alert from '#lib/components/ui/alert/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as Sheet from '#lib/components/ui/sheet/index.js';
	import { m } from '#lib/paraglide/messages.js';
	import ProfileForm from './profile-form.svelte';

	type Profile = components['schemas']['ProfileDto'];

	const server = createQuery(serverQuery);
	const instance = $derived(server.data?.name ?? 'lum');
	const profiles = createQuery(readerProfilesQuery);

	let editing = $state<Profile | undefined>();

	const remove = createMutation(() => ({
		mutationFn: (profile: Profile) =>
			api.DELETE('/users/me/reader-profiles/{profile_id}', {
				params: { path: { profile_id: profile.id } }
			}),
		onSuccess: () => queryClient.invalidateQueries({ queryKey: readerProfilesQuery().queryKey })
	}));
</script>

<Panel title={m.reader_profiles()} description={m.reader_profiles_description()}>
	{#if profiles.error}
		<Alert.Root variant="destructive">
			<Alert.Description>{describe(profiles.error, instance)}</Alert.Description>
		</Alert.Root>
	{:else if (profiles.data?.items ?? []).length === 0}
		<p class="text-sm text-muted-foreground">{m.reader_profiles_empty()}</p>
	{:else if profiles.data}
		<ul class="grid gap-2">
			{#each profiles.data.items ?? [] as profile (profile.id)}
				<li class="flex items-center gap-3 rounded-lg border px-4 py-3">
					<div class="grid min-w-0 flex-1 gap-0.5">
						<span class="truncate font-medium">{profile.name}</span>
						<span class="text-sm text-muted-foreground">
							{profile.flow.value === 'paged' ? m.reader_paged() : m.reader_scrolled()}
						</span>
					</div>
					<Button variant="outline" size="sm" onclick={() => (editing = profile)}>
						<SteadyLabel label={m.edit()} />
					</Button>
					<Button
						variant="ghost"
						size="sm"
						disabled={remove.isPending}
						onclick={() => remove.mutate(profile)}
					>
						<SteadyLabel label={m.delete()} />
					</Button>
				</li>
			{/each}
		</ul>
	{/if}
	{#if remove.error}
		<Alert.Root variant="destructive">
			<Alert.Description>{describe(remove.error, instance)}</Alert.Description>
		</Alert.Root>
	{/if}
</Panel>

<Sheet.Root open={editing !== undefined} onOpenChange={(open) => !open && (editing = undefined)}>
	<Sheet.Content side="right" class="overflow-y-auto">
		<Sheet.Header>
			<Sheet.Title>{editing?.name}</Sheet.Title>
		</Sheet.Header>
		{#if editing}
			<div class="px-4 pb-6">
				{#key editing.id}
					<ProfileForm profile={editing} onsaved={(saved) => (editing = saved)} />
				{/key}
			</div>
		{/if}
	</Sheet.Content>
</Sheet.Root>
