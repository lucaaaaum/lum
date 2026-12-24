<script lang="ts">
	import SteadyText from '#lib/components/steady-text.svelte';
	import { createMutation, createQuery } from '@tanstack/svelte-query';
	import { Lock } from '@lucide/svelte';
	import { api, bodyOf } from '#lib/api/client.js';
	import { describe } from '#lib/api/errors.js';
	import {
		publicSettingsQuery,
		queryClient,
		serverQuery,
		systemSettingsQuery
	} from '#lib/api/queries.js';
	import type { components } from '#lib/api/schema.js';
	import SaveBar from '#lib/components/save-bar.svelte';
	import SelectField from '#lib/components/select-field.svelte';
	import InstanceHeader from '#lib/components/instance-header.svelte';
	import PagesField from '#lib/components/pages-field.svelte';
	import FieldGrid from '#lib/components/field-grid.svelte';
	import Panel from '#lib/components/panel.svelte';
	import SwitchField from '#lib/components/switch-field.svelte';
	import * as Alert from '#lib/components/ui/alert/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import { m } from '#lib/paraglide/messages.js';

	type Settings = components['schemas']['SystemSettingsDto'];
	type Changes = components['schemas']['SystemSettingsChangesDto'];
	type Source = components['schemas']['MetadataSourcesSettingDto']['value'] & {};
	type AgentSource = components['schemas']['AgentSourcesSettingDto']['value'] & {};

	const sources: { value: Source[number]; label: string; hint: string }[] = [
		{ value: 'openlibrary', label: 'Open Library', hint: m.source_openlibrary_hint() }
	];
	const agentSources: { value: AgentSource[number]; label: string; hint: string }[] = [
		{ value: 'openlibrary', label: 'Open Library', hint: m.agent_source_openlibrary_hint() },
		{ value: 'wikimedia', label: 'Wikimedia', hint: m.source_wikimedia_hint() }
	];

	const server = createQuery(serverQuery);
	const instance = $derived(server.data?.name ?? 'lum');
	const settings = createQuery(systemSettingsQuery);

	let draft = $state<ReturnType<typeof draftFrom> | null>(null);
	$effect(() => {
		if (settings.data && draft === null) {
			draft = draftFrom(settings.data);
		}
	});

	function draftFrom(settings: Settings) {
		return {
			name: settings.instance.name.value,
			registration: settings.auth.registration.value,
			user_visibility: settings.auth.user_visibility.value,
			download: settings.documents.download.value,
			identification: settings.documents.identification.value,
			reading_visibility: settings.reading.visibility.value,
			annotation_visibility: settings.annotations.visibility.value,
			layout: settings.library.layout.value,
			template: settings.library.template.value,
			fetch_ahead: settings.reader.fetch_ahead.value,
			fetch_behind: settings.reader.fetch_behind.value,
			sources: Object.fromEntries(
				sources.map(({ value }) => [
					value,
					settings.metadata.sources.value?.includes(value) ?? false
				])
			),
			agent_sources: Object.fromEntries(
				agentSources.map(({ value }) => [
					value,
					settings.metadata.agent_sources.value?.includes(value) ?? false
				])
			)
		};
	}

	// Only what the administrator changed is sent, so a setting the
	// configuration locks is never part of the request.
	function changesFrom(draft: ReturnType<typeof draftFrom>, settings: Settings): Changes {
		const changes: Changes = {};
		const chosenSources = sources.map(({ value }) => value).filter((value) => draft.sources[value]);
		const chosenAgentSources = agentSources
			.map(({ value }) => value)
			.filter((value) => draft.agent_sources[value]);
		if (draft.name !== settings.instance.name.value) {
			changes.instance = { name: draft.name };
		}
		if (draft.registration !== settings.auth.registration.value) {
			changes.auth = { ...changes.auth, registration: draft.registration };
		}
		if (draft.user_visibility !== settings.auth.user_visibility.value) {
			changes.auth = { ...changes.auth, user_visibility: draft.user_visibility };
		}
		if (draft.download !== settings.documents.download.value) {
			changes.documents = { ...changes.documents, download: draft.download };
		}
		if (draft.identification !== settings.documents.identification.value) {
			changes.documents = { ...changes.documents, identification: draft.identification };
		}
		if (draft.reading_visibility !== settings.reading.visibility.value) {
			changes.reading = { visibility: draft.reading_visibility };
		}
		if (draft.annotation_visibility !== settings.annotations.visibility.value) {
			changes.annotations = { visibility: draft.annotation_visibility };
		}
		if (draft.layout !== settings.library.layout.value) {
			changes.library = { ...changes.library, layout: draft.layout };
		}
		if (draft.template !== settings.library.template.value) {
			changes.library = { ...changes.library, template: draft.template };
		}
		if (draft.fetch_ahead !== settings.reader.fetch_ahead.value) {
			changes.reader = { ...changes.reader, fetch_ahead: draft.fetch_ahead };
		}
		if (draft.fetch_behind !== settings.reader.fetch_behind.value) {
			changes.reader = { ...changes.reader, fetch_behind: draft.fetch_behind };
		}
		if (chosenSources.join() !== (settings.metadata.sources.value ?? []).join()) {
			changes.metadata = { sources: chosenSources };
		}
		if (chosenAgentSources.join() !== (settings.metadata.agent_sources.value ?? []).join()) {
			changes.metadata = { ...changes.metadata, agent_sources: chosenAgentSources };
		}
		return changes;
	}

	const changes = $derived(draft && settings.data ? changesFrom(draft, settings.data) : {});
	const changed = $derived(Object.keys(changes).length > 0);

	const save = createMutation(() => ({
		mutationFn: (changes: Changes) => bodyOf(api.PATCH('/system/settings', { body: changes })),
		onSuccess: (saved: Settings) => {
			queryClient.setQueryData(systemSettingsQuery().queryKey, saved);
			queryClient.invalidateQueries({ queryKey: ['server'] });
			queryClient.invalidateQueries({ queryKey: publicSettingsQuery().queryKey });
			draft = draftFrom(saved);
		}
	}));
</script>

<svelte:head>
	<title>{m.system_settings()} · {instance}</title>
</svelte:head>

{#snippet lockedNote(locked: boolean)}
	{#if locked}
		<p class="flex items-center gap-1.5 text-sm text-muted-foreground">
			<Lock class="size-3.5 shrink-0" aria-hidden="true" />{m.setting_locked()}
		</p>
	{/if}
{/snippet}

<div class="grid gap-6">
	<InstanceHeader title={m.system_settings()} />

	{#if settings.error}
		<Alert.Root variant="destructive">
			<Alert.Description>
				{describe(settings.error, instance, { 403: m.system_settings_admin_only() })}
			</Alert.Description>
		</Alert.Root>
	{:else if settings.data && draft}
		{@const current = settings.data}
		<form
			id="instance-settings-form"
			class="grid gap-6"
			onsubmit={(event) => {
				event.preventDefault();
				save.mutate(changes);
			}}
		>
			<Panel title={m.instance()}>
				<div class="grid max-w-md gap-2">
					<Label for="instance-name">{m.instance_name()}</Label>
					<Input
						id="instance-name"
						bind:value={draft.name}
						maxlength={100}
						required
						disabled={current.instance.name.locked}
						aria-describedby="instance-name-hint"
					/>
					<p id="instance-name-hint" class="text-sm text-muted-foreground">
						<SteadyText text={m.instance_name_hint()} />
					</p>
					{@render lockedNote(current.instance.name.locked)}
				</div>
			</Panel>

			<Panel title={m.accounts()}>
				<FieldGrid>
					<div class="grid gap-2">
						<SelectField
							bind:value={draft.registration}
							id="registration"
							label={m.registration()}
							disabled={current.auth.registration.locked}
							options={[
								{
									value: 'closed',
									label: m.registration_closed_label(),
									hint: m.registration_closed_hint()
								},
								{
									value: 'admin_invitations',
									label: m.registration_admin_invitations_label(),
									hint: m.registration_admin_invitations_hint()
								},
								{
									value: 'invitations',
									label: m.registration_invitations_label(),
									hint: m.registration_invitations_hint()
								},
								{
									value: 'open',
									label: m.registration_open_label(),
									hint: m.registration_open_hint()
								}
							]}
						/>
						{#if draft.registration !== current.auth.registration.value}
							<p class="text-sm text-muted-foreground">
								<SteadyText text={m.registration_links_note()} />
							</p>
						{/if}
						{@render lockedNote(current.auth.registration.locked)}
					</div>
				</FieldGrid>
			</Panel>

			<Panel title={m.sharing()} description={m.instance_sharing_description()}>
				<FieldGrid>
					<div class="grid gap-2">
						<SelectField
							bind:value={draft.user_visibility}
							id="user-visibility"
							label={m.user_visibility()}
							disabled={current.auth.user_visibility.locked}
							options={[
								{
									value: 'user_choice',
									label: m.user_visibility_choice(),
									hint: m.user_visibility_choice_hint()
								},
								{
									value: 'public',
									label: m.user_visibility_public(),
									hint: m.user_visibility_public_hint()
								},
								{
									value: 'private',
									label: m.user_visibility_private(),
									hint: m.user_visibility_private_hint()
								}
							]}
						/>
						{@render lockedNote(current.auth.user_visibility.locked)}
					</div>
					<div class="grid gap-2">
						<SelectField
							bind:value={draft.download}
							id="download"
							label={m.document_download()}
							disabled={current.documents.download.locked}
							options={[
								{
									value: 'owner_choice',
									label: m.download_owner_choice(),
									hint: m.download_owner_choice_hint()
								},
								{ value: 'allowed', label: m.download_allowed(), hint: m.download_allowed_hint() },
								{
									value: 'forbidden',
									label: m.download_forbidden(),
									hint: m.download_forbidden_hint()
								}
							]}
						/>
						{@render lockedNote(current.documents.download.locked)}
					</div>
					<div class="grid gap-2">
						<SelectField
							bind:value={draft.identification}
							id="identification"
							label={m.document_identification()}
							disabled={current.documents.identification.locked}
							options={[
								{
									value: 'owner_choice',
									label: m.identification_owner_choice(),
									hint: m.identification_owner_choice_hint()
								},
								{
									value: 'owner',
									label: m.identification_owner(),
									hint: m.identification_owner_hint()
								},
								{
									value: 'everyone',
									label: m.identification_everyone(),
									hint: m.identification_everyone_hint()
								},
								{
									value: 'admin',
									label: m.identification_admin(),
									hint: m.identification_admin_hint()
								}
							]}
						/>
						{@render lockedNote(current.documents.identification.locked)}
					</div>
					<div class="grid gap-2">
						<SelectField
							bind:value={draft.reading_visibility}
							id="reading-visibility"
							label={m.reading_visibility_policy()}
							disabled={current.reading.visibility.locked}
							options={[
								{
									value: 'user_choice',
									label: m.reading_visibility_user_choice(),
									hint: m.reading_visibility_user_choice_hint()
								},
								{
									value: 'private',
									label: m.reading_visibility_private(),
									hint: m.reading_visibility_private_hint()
								}
							]}
						/>
						{@render lockedNote(current.reading.visibility.locked)}
					</div>
					<div class="grid gap-2">
						<SelectField
							bind:value={draft.annotation_visibility}
							id="annotation-visibility"
							label={m.annotation_visibility_policy()}
							disabled={current.annotations.visibility.locked}
							options={[
								{
									value: 'user_choice',
									label: m.reading_visibility_user_choice(),
									hint: m.annotation_visibility_user_choice_hint()
								},
								{
									value: 'private',
									label: m.reading_visibility_private(),
									hint: m.annotation_visibility_private_hint()
								}
							]}
						/>
						{@render lockedNote(current.annotations.visibility.locked)}
					</div>
				</FieldGrid>
			</Panel>

			<Panel title={m.library()} description={m.library_description()}>
				<FieldGrid>
					<div class="grid gap-2">
						<SelectField
							bind:value={draft.layout}
							id="layout"
							label={m.library_layout()}
							disabled={current.library.layout.locked}
							options={[
								{
									value: 'organized',
									label: m.layout_organized(),
									hint: m.layout_organized_hint()
								},
								{ value: 'fixed', label: m.layout_fixed(), hint: m.layout_fixed_hint() },
								{ value: 'flat', label: m.layout_flat(), hint: m.layout_flat_hint() }
							]}
						/>
						{@render lockedNote(current.library.layout.locked)}
					</div>
					<div class="col-span-full grid gap-2">
						<Label for="template">{m.library_template()}</Label>
						<Input
							id="template"
							class="font-mono"
							bind:value={draft.template}
							maxlength={1000}
							required
							spellcheck={false}
							autocapitalize="none"
							disabled={current.library.template.locked}
							aria-describedby="template-hint"
						/>
						<p id="template-hint" class="text-sm text-muted-foreground">
							<SteadyText text={m.library_template_hint()} />
							<code class="text-xs break-words">
								{'{author} {authors} {work} {title} {subtitle} {part} {language} {publisher} {year} {isbn} {translator}'}
							</code>
						</p>
						{@render lockedNote(current.library.template.locked)}
					</div>
				</FieldGrid>
			</Panel>

			<Panel title={m.metadata_sources()} description={m.metadata_sources_description()}>
				<FieldGrid>
					{#each sources as source (source.value)}
						<SwitchField
							bind:checked={draft.sources[source.value]}
							id="source-{source.value}"
							label={source.label}
							hint={source.hint}
							disabled={current.metadata.sources.locked}
						/>
					{/each}
				</FieldGrid>
				{@render lockedNote(current.metadata.sources.locked)}
			</Panel>

			<Panel title={m.agent_sources()} description={m.agent_sources_description()}>
				<FieldGrid>
					{#each agentSources as source (source.value)}
						<SwitchField
							bind:checked={draft.agent_sources[source.value]}
							id="agent-source-{source.value}"
							label={source.label}
							hint={source.hint}
							disabled={current.metadata.agent_sources.locked}
						/>
					{/each}
				</FieldGrid>
				{@render lockedNote(current.metadata.agent_sources.locked)}
			</Panel>

			<Panel title={m.reader_limits()} description={m.reader_limits_description()}>
				<FieldGrid>
					<div class="grid gap-2">
						<PagesField
							bind:value={draft.fetch_ahead}
							id="fetch-ahead"
							label={m.reader_fetch_ahead_limit()}
							hint={m.reader_fetch_limit_hint()}
							disabled={current.reader.fetch_ahead.locked}
						/>
						{@render lockedNote(current.reader.fetch_ahead.locked)}
					</div>
					<div class="grid gap-2">
						<PagesField
							bind:value={draft.fetch_behind}
							id="fetch-behind"
							label={m.reader_fetch_behind_limit()}
							hint={m.reader_fetch_limit_hint()}
							disabled={current.reader.fetch_behind.locked}
						/>
						{@render lockedNote(current.reader.fetch_behind.locked)}
					</div>
				</FieldGrid>
			</Panel>
		</form>
	{/if}
	{#if draft}
		<SaveBar
			form="instance-settings-form"
			{changed}
			pending={save.isPending}
			saved={save.isSuccess}
			error={save.error
				? describe(save.error, instance, { 409: m.setting_locked_conflict() })
				: undefined}
			ondiscard={() => settings.data && (draft = draftFrom(settings.data))}
		/>
	{/if}
</div>
