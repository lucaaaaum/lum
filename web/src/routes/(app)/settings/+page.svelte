<script lang="ts">
	import SteadyLabel from '#lib/components/steady-label.svelte';
	import ShortcutSettings from '#lib/components/shortcut-settings.svelte';
	import { resolve } from '$app/paths';
	import { Settings2 } from '@lucide/svelte';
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
	import SaveBar from '#lib/components/save-bar.svelte';
	import SelectField from '#lib/components/select-field.svelte';
	import PagesField from '#lib/components/pages-field.svelte';
	import SwitchField from '#lib/components/switch-field.svelte';
	import FieldGrid from '#lib/components/field-grid.svelte';
	import Panel from '#lib/components/panel.svelte';
	import * as Alert from '#lib/components/ui/alert/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { deviceLocale, nameOf } from '#lib/language.js';
	import { m } from '#lib/paraglide/messages.js';
	import { baseLocale, locales } from '#lib/paraglide/runtime.js';
	import ProfileList from '#lib/reader/profile-list.svelte';

	type Settings = Omit<components['schemas']['SettingsDto'], '$schema'>;
	// An empty language leaves it to each device, as the API takes it.
	// The shortcuts save as they change, on their own section.
	type Draft = Required<Omit<Settings, 'single_key_shortcuts' | 'shortcut_keys'>>;

	const server = createQuery(serverQuery);
	const instance = $derived(server.data?.name ?? 'lum');
	const me = createQuery(meQuery);
	const settings = createQuery(mySettingsQuery);
	const publicSettings = createQuery(publicSettingsQuery);

	let draft = $state<Draft | null>(null);
	$effect(() => {
		if (settings.data && draft === null) {
			draft = draftFrom(settings.data);
		}
	});

	function draftFrom({
		default_document_visibility,
		default_document_downloadable,
		default_document_others_may_identify,
		profile_visibility,
		default_reading_visibility,
		default_annotation_visibility,
		default_shelf_visibility,
		resume_abandoned_readings,
		new_collections_of_book,
		reader_fetch_ahead,
		reader_fetch_behind,
		motion,
		theme,
		color_scheme,
		book_view,
		interface_language
	}: Settings): Draft {
		return {
			default_document_visibility,
			default_document_downloadable,
			default_document_others_may_identify,
			profile_visibility,
			default_reading_visibility,
			default_annotation_visibility,
			default_shelf_visibility,
			resume_abandoned_readings,
			new_collections_of_book,
			reader_fetch_ahead,
			reader_fetch_behind,
			motion,
			theme,
			color_scheme,
			book_view,
			interface_language: interface_language ?? ''
		};
	}

	// Only what the user changed is sent: the reader fetches shown are bounded
	// by the instance, and sending them back unchanged would replace a choice
	// the server keeps for when the limit is raised again.
	function changesFrom(draft: Draft, saved: Settings): Partial<Draft> {
		const current = draftFrom(saved);
		return Object.fromEntries(
			Object.entries(draft).filter(([key, value]) => current[key as keyof Draft] !== value)
		);
	}

	const changes = $derived(draft && settings.data ? changesFrom(draft, settings.data) : {});
	const changed = $derived(Object.keys(changes).length > 0);

	const save = createMutation(() => ({
		mutationFn: (changes: Partial<Draft>) =>
			bodyOf(api.PATCH('/users/me/settings', { body: changes })),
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
	<div class="flex flex-wrap items-center justify-between gap-4">
		<h1 data-slot="plate" class="text-2xl font-semibold">{m.settings()}</h1>
		{#if me.data?.role === 'admin'}
			<Button variant="outline" href={resolve('/(app)/settings/system')}>
				<Settings2 aria-hidden="true" /><SteadyLabel label={m.system_settings()} />
			</Button>
		{/if}
	</div>

	{#if me.data}
		<Panel title={m.account()}>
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
		</Panel>
	{/if}

	{#if settings.error}
		<Alert.Root variant="destructive">
			<Alert.Description>{describe(settings.error, instance)}</Alert.Description>
		</Alert.Root>
	{:else if draft}
		<form
			id="settings-form"
			class="grid gap-6"
			onsubmit={(event) => {
				event.preventDefault();
				save.mutate(changes);
			}}
		>
			<Panel title={m.display()}>
				<FieldGrid>
					<SelectField
						bind:value={draft.interface_language}
						id="interface-language"
						label={m.interface_language_legend()}
						description={m.interface_language_description()}
						options={[
							{
								value: '',
								label: m.interface_language_automatic(),
								hint: m.interface_language_automatic_hint({
									language: nameOf(deviceLocale() ?? baseLocale)
								})
							},
							...locales.map((locale) => ({ value: locale, label: nameOf(locale), lang: locale }))
						]}
					/>

					<SelectField
						bind:value={draft.color_scheme}
						id="color-scheme"
						label={m.color_scheme()}
						description={m.color_scheme_description()}
						options={[
							{
								value: 'system',
								label: m.color_scheme_system(),
								hint: m.color_scheme_system_hint()
							},
							{ value: 'light', label: m.color_scheme_light() },
							{ value: 'dark', label: m.color_scheme_dark() }
						]}
					/>
					<SelectField
						bind:value={draft.theme}
						id="theme"
						label={m.theme()}
						description={m.theme_description()}
						options={[
							{ value: 'paper', label: m.theme_paper(), hint: m.theme_paper_hint() },
							{ value: 'desk', label: m.theme_desk(), hint: m.theme_desk_hint() },
							{ value: 'cabinet', label: m.theme_cabinet(), hint: m.theme_cabinet_hint() },
							{ value: 'plain', label: m.theme_plain(), hint: m.theme_plain_hint() }
						]}
					/>
					<SelectField
						bind:value={draft.book_view}
						id="book-view"
						label={m.book_view()}
						description={m.book_view_description()}
						options={[
							{ value: 'front', label: m.book_view_front(), hint: m.book_view_front_hint() },
							{ value: 'above', label: m.book_view_above(), hint: m.book_view_above_hint() },
							{
								value: 'above_turned',
								label: m.book_view_above_turned(),
								hint: m.book_view_above_turned_hint()
							},
							{ value: 'side', label: m.book_view_side(), hint: m.book_view_side_hint() },
							{
								value: 'side_perspective',
								label: m.book_view_side_perspective(),
								hint: m.book_view_side_perspective_hint()
							}
						]}
					/>
					<SelectField
						bind:value={draft.motion}
						id="motion"
						label={m.motion()}
						description={m.motion_description()}
						options={[
							{ value: 'system', label: m.motion_system(), hint: m.motion_system_hint() },
							{ value: 'reduce', label: m.motion_reduce(), hint: m.motion_reduce_hint() },
							{ value: 'full', label: m.motion_full(), hint: m.motion_full_hint() }
						]}
					/>
				</FieldGrid>
			</Panel>

			<Panel title={m.sharing()} description={m.sharing_description({ instance })}>
				<FieldGrid>
					<SelectField
						bind:value={draft.default_document_visibility}
						id="default-document-visibility"
						label={m.new_documents_visibility()}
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
					{#if publicSettings.data?.documents.identification === 'owner_choice'}
						<SwitchField
							bind:checked={draft.default_document_others_may_identify}
							id="default-document-others-may-identify"
							label={m.others_may_identify()}
							hint={m.new_documents_others_may_identify_hint()}
						/>
					{/if}

					<SelectField
						bind:value={draft.default_shelf_visibility}
						id="default-shelf-visibility"
						label={m.new_shelves_visibility()}
						options={[
							{ value: 'private', label: m.visibility_private(), hint: m.shelf_private_hint() },
							{
								value: 'public',
								label: m.visibility_public(),
								hint: m.shelf_public_hint({ instance })
							}
						]}
					/>

					{#if publicSettings.data?.reading.visibility === 'user_choice'}
						<SelectField
							bind:value={draft.default_reading_visibility}
							id="default-reading-visibility"
							label={m.new_readings_visibility()}
							description={m.new_readings_visibility_hint()}
							options={[
								{ value: 'private', label: m.reading_visibility_private_option() },
								{ value: 'public', label: m.reading_visibility_public_option() }
							]}
						/>
					{/if}
					{#if publicSettings.data?.annotations.visibility === 'user_choice'}
						<SelectField
							bind:value={draft.default_annotation_visibility}
							id="default-annotation-visibility"
							label={m.new_annotations_visibility()}
							description={m.new_annotations_visibility_hint()}
							options={[
								{ value: 'private', label: m.reading_visibility_private_option() },
								{ value: 'public', label: m.annotation_visibility_public_option() }
							]}
						/>
					{/if}
					{#if publicSettings.data?.auth.user_visibility === 'user_choice'}
						<SelectField
							bind:value={draft.profile_visibility}
							id="profile-visibility"
							label={m.profile_visibility()}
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
				</FieldGrid>
			</Panel>

			{#if publicSettings.data}
				{@const limit = publicSettings.data.reader}
				<Panel title={m.reading()}>
					<FieldGrid>
						<PagesField
							bind:value={draft.reader_fetch_ahead}
							id="reader-fetch-ahead"
							label={m.reader_fetch_ahead()}
							hint={m.reader_fetch_ahead_hint({ limit: limit.fetch_ahead, instance })}
							max={limit.fetch_ahead}
						/>
						<PagesField
							bind:value={draft.reader_fetch_behind}
							id="reader-fetch-behind"
							label={m.reader_fetch_behind()}
							hint={m.reader_fetch_behind_hint({ limit: limit.fetch_behind, instance })}
							max={limit.fetch_behind}
						/>
						<SwitchField
							bind:checked={draft.resume_abandoned_readings}
							id="resume-abandoned-readings"
							label={m.resume_abandoned()}
							hint={m.resume_abandoned_hint()}
						/>
						<SwitchField
							bind:checked={draft.new_collections_of_book}
							id="new-collections-of-book"
							label={m.new_collections_of_book()}
							hint={m.new_collections_of_book_hint()}
						/>
					</FieldGrid>
				</Panel>
			{/if}
		</form>
	{/if}

	<ShortcutSettings />

	<ProfileList />
	{#if draft}
		<SaveBar
			form="settings-form"
			{changed}
			pending={save.isPending}
			saved={save.isSuccess}
			error={save.error ? describe(save.error, instance) : undefined}
			ondiscard={() => settings.data && (draft = draftFrom(settings.data))}
		/>
	{/if}
</div>
