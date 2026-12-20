<script lang="ts">
	import { createMutation, createQuery } from '@tanstack/svelte-query';
	import { api, bodyOf } from '#lib/api/client.js';
	import { describe } from '#lib/api/errors.js';
	import {
		meQuery,
		mySettingsQuery,
		publicSettingsQuery,
		queryClient,
		serverQuery
	} from '#lib/api/queries.js';
	import type { components } from '#lib/api/schema.js';
	import ChoiceField from '#lib/components/choice-field.svelte';
	import SwitchField from '#lib/components/switch-field.svelte';
	import * as Alert from '#lib/components/ui/alert/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { m } from '#lib/paraglide/messages.js';

	type Settings = Omit<components['schemas']['SettingsDto'], '$schema'>;

	const server = createQuery(serverQuery);
	const instance = $derived(server.data?.name ?? 'lum');
	const me = createQuery(meQuery);
	const settings = createQuery(mySettingsQuery);
	const publicSettings = createQuery(publicSettingsQuery);

	let draft = $state<Settings | null>(null);
	$effect(() => {
		if (settings.data && draft === null) {
			draft = draftFrom(settings.data);
		}
	});

	function draftFrom({
		default_document_visibility,
		default_document_downloadable,
		profile_visibility
	}: Settings): Settings {
		return { default_document_visibility, default_document_downloadable, profile_visibility };
	}

	const changed = $derived(
		draft !== null &&
			settings.data !== undefined &&
			JSON.stringify(draft) !== JSON.stringify(draftFrom(settings.data))
	);

	const save = createMutation(() => ({
		mutationFn: (changes: Settings) => bodyOf(api.PATCH('/users/me/settings', { body: changes })),
		onSuccess: (saved: Settings) => {
			queryClient.setQueryData(mySettingsQuery().queryKey, saved);
			draft = draftFrom(saved);
		}
	}));
</script>

<svelte:head>
	<title>{m.settings()} · {instance}</title>
</svelte:head>

<div class="grid gap-6">
	<h1 class="text-2xl font-semibold">{m.settings()}</h1>

	{#if me.data}
		<section class="grid gap-3">
			<h2 class="text-lg font-medium">{m.account()}</h2>
			<dl class="grid gap-x-6 gap-y-2 text-sm sm:grid-cols-[max-content_1fr]">
				<dt class="text-muted-foreground">{m.username()}</dt>
				<dd class="break-all">{me.data.username}</dd>
				{#if me.data.name}
					<dt class="text-muted-foreground">{m.name()}</dt>
					<dd class="break-words">{me.data.name}</dd>
				{/if}
				<dt class="text-muted-foreground">{m.role()}</dt>
				<dd>{me.data.role === 'admin' ? m.role_admin() : m.role_member()}</dd>
			</dl>
		</section>
	{/if}

	{#if settings.error}
		<Alert.Root variant="destructive">
			<Alert.Description>{describe(settings.error, instance)}</Alert.Description>
		</Alert.Root>
	{:else if draft}
		<form
			class="grid gap-6 border-t pt-6"
			onsubmit={(event) => {
				event.preventDefault();
				if (draft) {
					save.mutate($state.snapshot(draft));
				}
			}}
		>
			<h2 class="text-lg font-medium">{m.new_documents()}</h2>
			<ChoiceField
				bind:value={draft.default_document_visibility}
				name="default-document-visibility"
				legend={m.new_documents_visibility()}
				options={[
					{
						value: 'private',
						label: m.visibility_private(),
						hint: m.visibility_private_hint()
					},
					{
						value: 'public',
						label: m.visibility_public(),
						hint: m.visibility_public_hint({ instance })
					}
				]}
			/>
			{#if publicSettings.data?.documents.download === 'owner_choice'}
				<SwitchField
					bind:checked={draft.default_document_downloadable}
					id="default-document-downloadable"
					label={m.downloadable()}
					hint={m.new_documents_downloadable_hint()}
				/>
			{/if}

			{#if publicSettings.data?.auth.user_visibility === 'user_choice'}
				<h2 class="border-t pt-6 text-lg font-medium">{m.profile()}</h2>
				<ChoiceField
					bind:value={draft.profile_visibility}
					name="profile-visibility"
					legend={m.profile_visibility()}
					options={[
						{
							value: 'private',
							label: m.visibility_private(),
							hint: m.profile_private_hint({ instance })
						},
						{
							value: 'public',
							label: m.visibility_public(),
							hint: m.visibility_public_hint({ instance })
						}
					]}
				/>
			{/if}

			{#if save.error}
				<Alert.Root variant="destructive">
					<Alert.Description class="whitespace-pre-line">
						{describe(save.error, instance)}
					</Alert.Description>
				</Alert.Root>
			{/if}

			<div class="flex items-center gap-3">
				<Button type="submit" disabled={!changed || save.isPending}>{m.save()}</Button>
				{#if changed}
					<Button
						variant="ghost"
						onclick={() => settings.data && (draft = draftFrom(settings.data))}
						disabled={save.isPending}
					>
						{m.discard_changes()}
					</Button>
				{:else if save.isSuccess}
					<span class="text-sm text-muted-foreground" role="status">{m.saved()}</span>
				{/if}
			</div>
		</form>
	{/if}
</div>
