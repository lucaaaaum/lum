<script lang="ts">
	import SteadyLabel from '#lib/components/steady-label.svelte';
	import { createMutation, createQuery } from '@tanstack/svelte-query';
	import { untrack } from 'svelte';
	import { api, bodyOf } from '#lib/api/client.js';
	import { describe } from '#lib/api/errors.js';
	import {
		mySettingsQuery,
		publicSettingsQuery,
		queryClient,
		readerProfilesQuery,
		serverQuery
	} from '#lib/api/queries.js';
	import type { components } from '#lib/api/schema.js';
	import SelectField from '#lib/components/select-field.svelte';
	import PagesField from '#lib/components/pages-field.svelte';
	import StepperField from '#lib/components/stepper-field.svelte';
	import TypefaceSpecimens from './typeface-specimens.svelte';
	import SwitchField from '#lib/components/switch-field.svelte';
	import * as Alert from '#lib/components/ui/alert/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import * as Tabs from '#lib/components/ui/tabs/index.js';
	import { m } from '#lib/paraglide/messages.js';
	import ColumnsField from './columns-field.svelte';
	import FlowField from './flow-field.svelte';
	import PaletteField from './palette-field.svelte';
	import { loadTypeface } from './typefaces.js';
	import { colorsOf, fontFamilyOf, textSizeOf } from './typography.js';

	type Profile = components['schemas']['ProfileDto'];
	type Changes = components['schemas']['UpdateReaderProfileRequestBody'];
	type Setting = NonNullable<Changes['restore']>[number];

	let {
		profile,
		onsaved,
		oncancel
	}: {
		/** The profile to change; without one, the form creates a profile. */
		profile?: Profile;
		onsaved?: (profile: Profile) => void;
		oncancel?: () => void;
	} = $props();

	const server = createQuery(serverQuery);
	const instance = $derived(server.data?.name ?? 'lum');
	const publicSettings = createQuery(publicSettingsQuery);
	const account = createQuery(mySettingsQuery);

	const wheelOptions = $derived([
		{ value: 'forward' as const, label: m.reader_wheel_forward() },
		{ value: 'backward' as const, label: m.reader_wheel_backward() },
		{ value: 'off' as const, label: m.reader_wheel_off() }
	]);

	const popupFields = $derived([
		{
			setting: 'note_popups' as const,
			label: m.reader_note_popups(),
			hint: m.reader_note_popups_hint()
		},
		{
			setting: 'link_popups' as const,
			label: m.reader_link_popups(),
			hint: m.reader_link_popups_hint()
		},
		{
			setting: 'external_link_popups' as const,
			label: m.reader_external_link_popups(),
			hint: m.reader_external_link_popups_hint()
		}
	]);

	// What a new profile starts from, as SystemDefault in internal/domain/reader.
	const systemDefault = {
		flow: 'paged',
		wheel_paging: 'forward',
		column_count: 2,
		font_size: 100,
		line_height: 1.5,
		typeface: 'serif',
		line_length: 60,
		letter_spacing: 0,
		word_spacing: 0,
		paragraph_spacing: 0,
		margin_inline: 24,
		margin_block: 32,
		text_align: 'start',
		hyphenation: false,
		palette: 'paper',
		text_color: '#221e19',
		background_color: '#f8f2e6',
		note_popups: true,
		link_popups: true,
		external_link_popups: true,
		announce_pages: true,
		hide_interface: false
	} as const;
	type Name = keyof typeof systemDefault;
	type Values = { [Each in Name]: Profile[Each]['value'] };
	const names = Object.keys(systemDefault) as Name[];
	const whole: Name[] = ['font_size', 'line_length', 'margin_inline', 'margin_block'];

	function valuesOf(profile: Profile | undefined): Values {
		return Object.fromEntries(
			names.map((name) => [name, profile?.[name].value ?? systemDefault[name]])
		) as Values;
	}

	function draftOf(profile: Profile | undefined) {
		return {
			...valuesOf(profile),
			name: profile?.name ?? m.reader_profile_default_name(),
			fetch_ahead: profile?.fetch_ahead.value,
			fetch_behind: profile?.fetch_behind.value
		};
	}

	let draft = $state(draftOf(untrack(() => profile)));

	// A new profile shows the user's own fetches, which it follows until the
	// user changes them here.
	const inherited = $derived({
		fetch_ahead: profile?.fetch_ahead.value ?? account.data?.reader_fetch_ahead,
		fetch_behind: profile?.fetch_behind.value ?? account.data?.reader_fetch_behind
	});
	$effect(() => {
		draft.fetch_ahead ??= inherited.fetch_ahead;
		draft.fetch_behind ??= inherited.fetch_behind;
	});

	$effect(() => {
		loadTypeface(draft.typeface).catch(() => {});
	});

	// Only what the user changed is sent, so a profile keeps following the
	// defaults for everything else. A new profile always takes the flow chosen
	// for it, since choosing one is what creating a profile asks.
	function changesOf(): Changes {
		const saved = valuesOf(profile);
		const changes: Changes = Object.fromEntries(
			names
				.map((name) => {
					const value = draft[name];
					return [name, whole.includes(name) ? Math.round(value as number) : value] as const;
				})
				.filter(([name, value]) => value !== saved[name])
		);
		if (!profile || draft.name.trim() !== profile.name) {
			changes.name = draft.name.trim();
		}
		if (!profile) {
			changes.flow = draft.flow;
		}
		if (draft.fetch_ahead !== undefined && draft.fetch_ahead !== inherited.fetch_ahead) {
			changes.fetch_ahead = draft.fetch_ahead;
		}
		if (draft.fetch_behind !== undefined && draft.fetch_behind !== inherited.fetch_behind) {
			changes.fetch_behind = draft.fetch_behind;
		}
		return changes;
	}

	const changes = $derived(changesOf());
	const changed = $derived(Object.keys(changes).length > 0);

	const save = createMutation(() => ({
		mutationFn: (changes: Changes) =>
			profile
				? bodyOf(
						api.PATCH('/users/me/reader-profiles/{profile_id}', {
							params: { path: { profile_id: profile.id } },
							body: changes
						})
					)
				: bodyOf(
						api.POST('/users/me/reader-profiles', {
							body: { ...changes, name: changes.name ?? draft.name.trim() }
						})
					),
		onSuccess: saved
	}));

	function saved(result: Profile) {
		queryClient.invalidateQueries({ queryKey: readerProfilesQuery().queryKey });
		draft = draftOf(result);
		onsaved?.(result);
	}

	function restore(settings: Setting[]) {
		save.mutate({ restore: settings });
	}

	const customized = $derived(
		profile
			? [...names, 'fetch_ahead' as const, 'fetch_behind' as const].filter(
					(setting) => profile[setting].customized
				)
			: []
	);

	const typefaceOptions = $derived([
		{ value: 'serif' as const, label: m.reader_typeface_serif() },
		{ value: 'sans_serif' as const, label: m.reader_typeface_sans_serif() },
		{ value: 'literata' as const, label: 'Literata', hint: m.reader_typeface_literata_hint() },
		{
			value: 'atkinson_hyperlegible' as const,
			label: 'Atkinson Hyperlegible',
			hint: m.reader_typeface_atkinson_hint()
		},
		{
			value: 'open_dyslexic' as const,
			label: 'OpenDyslexic',
			hint: m.reader_typeface_open_dyslexic_hint()
		},
		{
			value: 'publisher' as const,
			label: m.reader_typeface_publisher(),
			hint: m.reader_typeface_publisher_hint()
		}
	]);

	const alignOptions = $derived([
		{ value: 'start' as const, label: m.reader_text_align_start() },
		{
			value: 'justify' as const,
			label: m.reader_text_align_justify(),
			hint: m.reader_text_align_justify_hint()
		}
	]);

	const spacingFields = $derived([
		{ setting: 'letter_spacing' as const, label: m.reader_letter_spacing(), step: 0.02 },
		{ setting: 'word_spacing' as const, label: m.reader_word_spacing(), step: 0.04 },
		{ setting: 'paragraph_spacing' as const, label: m.reader_paragraph_spacing(), step: 0.25 }
	]);

	const pageFields = $derived([
		{
			setting: 'line_length' as const,
			label: m.reader_line_length(),
			unit: m.reader_line_length_unit(),
			min: 1,
			step: 5
		},
		{
			setting: 'margin_inline' as const,
			label: m.reader_margin_inline(),
			unit: 'px',
			min: 0,
			step: 4
		},
		{
			setting: 'margin_block' as const,
			label: m.reader_margin_block(),
			unit: 'px',
			min: 0,
			step: 4
		}
	]);

	const sample = $derived(colorsOf(draft));
</script>

{#snippet restoreButton(setting: Setting)}
	{#if profile}
		{#if profile[setting].customized}
			<Button
				variant="link"
				class="h-auto justify-self-start p-0"
				disabled={save.isPending}
				onclick={() => restore([setting])}
			>
				<SteadyLabel label={m.reader_restore_default()} />
			</Button>
		{:else}
			<p class="text-sm text-muted-foreground">{m.reader_setting_not_customized()}</p>
		{/if}
	{/if}
{/snippet}

{#snippet sampleText()}
	<p
		class="max-h-48 overflow-hidden rounded-lg border break-words"
		style:color={sample.text}
		style:background-color={sample.background}
		style:font-family={fontFamilyOf(draft.typeface)}
		style:font-size="{textSizeOf(draft.font_size)}rem"
		style:line-height={draft.line_height}
		style:letter-spacing="{draft.letter_spacing}em"
		style:word-spacing="{draft.word_spacing}em"
		style:text-align={draft.text_align}
		style:hyphens={draft.hyphenation || draft.text_align === 'justify' ? 'auto' : 'manual'}
		style:padding="1rem"
		style:max-width="calc({draft.line_length}ch + 2rem)"
	>
		{m.reader_text_sample()}
	</p>
{/snippet}

<!-- The simple level holds what R12 puts up front, the colors, the typeface
and the size, after the name and the flow that make a profile; the advanced
level holds every setting, those included, so nothing is hidden there. -->
{#snippet essentials(advanced: boolean)}
	<div class="grid gap-2">
		<Label for="profile-name">{m.reader_profile_name()}</Label>
		<Input
			id="profile-name"
			bind:value={draft.name}
			maxlength={100}
			required
			aria-describedby="profile-name-hint"
		/>
		<p id="profile-name-hint" class="text-sm text-muted-foreground">
			{m.reader_profile_name_hint()}
		</p>
	</div>
	<div class="grid gap-2">
		<FlowField bind:value={draft.flow} name="profile-flow" />
		{@render restoreButton('flow')}
	</div>
	{#if advanced && draft.flow === 'paged'}
		<div class="grid gap-2">
			<ColumnsField bind:value={draft.column_count} name="profile-columns" typography={draft} />
			{#if profile?.column_count.customized}{@render restoreButton('column_count')}{/if}
		</div>
	{/if}
	<fieldset class="grid gap-4">
		<legend class="mb-1 text-sm font-medium">{m.reader_text()}</legend>
		<p class="text-sm text-muted-foreground">{m.reader_text_hint()}</p>
		<div class="flex flex-wrap gap-x-8 gap-y-4">
			<div class="grid content-start gap-2">
				<StepperField
					bind:value={draft.font_size}
					id="profile-font-size"
					label={m.reader_font_size()}
					unit="%"
					min={1}
					step={10}
				/>
				{#if profile?.font_size.customized}{@render restoreButton('font_size')}{/if}
			</div>
			{#if advanced}
				<div class="grid content-start gap-2">
					<StepperField
						bind:value={draft.line_height}
						id="profile-line-height"
						label={m.reader_line_height()}
						min={1}
						step={0.1}
					/>
					{#if profile?.line_height.customized}{@render restoreButton('line_height')}{/if}
				</div>
			{/if}
		</div>
		<div class="grid gap-2">
			<TypefaceSpecimens
				bind:value={draft.typeface}
				id="profile-typeface-{advanced ? 'advanced' : 'simple'}"
				options={typefaceOptions}
			/>
			{#if profile?.typeface.customized}{@render restoreButton('typeface')}{/if}
		</div>
		<div class="grid gap-2">
			<PaletteField
				bind:value={draft.palette}
				bind:text={draft.text_color}
				bind:background={draft.background_color}
				name="profile-palette"
			/>
			{#if profile?.palette.customized}{@render restoreButton('palette')}{/if}
		</div>
		{@render sampleText()}
	</fieldset>
{/snippet}

<form
	class="grid gap-6"
	onsubmit={(event) => {
		event.preventDefault();
		save.mutate(changes);
	}}
>
	<Tabs.Root value="simple">
		<Tabs.List>
			<Tabs.Trigger value="simple">{m.reader_profile_simple()}</Tabs.Trigger>
			<Tabs.Trigger value="advanced">{m.reader_profile_advanced()}</Tabs.Trigger>
		</Tabs.List>
		<Tabs.Content value="simple" class="grid gap-6 pt-4">
			{@render essentials(false)}
		</Tabs.Content>
		<Tabs.Content value="advanced" class="grid gap-6 pt-4">
			{@render essentials(true)}
			<fieldset class="grid gap-4">
				<legend class="mb-1 text-sm font-medium">{m.reader_spacing()}</legend>
				<p class="text-sm text-muted-foreground">{m.reader_spacing_hint()}</p>
				<div class="flex flex-wrap gap-x-8 gap-y-4">
					{#each spacingFields as field (field.setting)}
						<div class="grid content-start gap-2">
							<StepperField
								bind:value={draft[field.setting]}
								id="profile-{field.setting}"
								label={field.label}
								min={0}
								step={field.step}
							/>
							{#if profile?.[field.setting].customized}{@render restoreButton(field.setting)}{/if}
						</div>
					{/each}
				</div>
			</fieldset>
			<fieldset class="grid gap-4">
				<legend class="mb-3 text-sm font-medium">{m.reader_page()}</legend>
				<div class="flex flex-wrap gap-x-8 gap-y-4">
					{#each pageFields as field (field.setting)}
						<div class="grid content-start gap-2">
							<StepperField
								bind:value={draft[field.setting]}
								id="profile-{field.setting}"
								label={field.label}
								unit={field.unit}
								min={field.min}
								step={field.step}
							/>
							{#if field.setting === 'line_length'}
								<!-- A printer's ruler: dragging it sets the line as the sample reflows; the value stays typed above (R12, R13). -->
								<input
									type="range"
									data-slot="ruler"
									class="w-48"
									min={20}
									max={120}
									step={1}
									bind:value={draft.line_length}
									aria-label={field.label}
									aria-valuetext="{draft.line_length} {field.unit}"
								/>
							{/if}
							{#if profile?.[field.setting].customized}{@render restoreButton(field.setting)}{/if}
						</div>
					{/each}
				</div>
			</fieldset>
			<div class="grid gap-2">
				<SelectField
					bind:value={draft.text_align}
					id="profile-text-align"
					label={m.reader_text_align()}
					options={alignOptions}
				/>
				{#if profile?.text_align.customized}{@render restoreButton('text_align')}{/if}
			</div>
			{#if draft.text_align === 'start'}
				<div class="grid gap-2">
					<SwitchField
						bind:checked={draft.hyphenation}
						id="profile-hyphenation"
						label={m.reader_hyphenation()}
						hint={m.reader_hyphenation_hint()}
					/>
					{#if profile?.hyphenation.customized}{@render restoreButton('hyphenation')}{/if}
				</div>
			{/if}
			{@render sampleText()}
			{#if draft.flow === 'paged'}
				<div class="grid gap-2">
					<SelectField
						bind:value={draft.wheel_paging}
						id="profile-wheel-paging"
						label={m.reader_wheel_paging()}
						description={m.reader_wheel_paging_hint()}
						options={wheelOptions}
					/>
					{@render restoreButton('wheel_paging')}
				</div>
			{/if}
			<div class="grid gap-2">
				<SwitchField
					bind:checked={draft.hide_interface}
					id="profile-hide_interface"
					label={m.reader_open_without_interface()}
					hint={m.reader_open_without_interface_hint()}
				/>
				{@render restoreButton('hide_interface')}
			</div>
			{#if publicSettings.data && draft.fetch_ahead !== undefined && draft.fetch_behind !== undefined}
				{@const limit = publicSettings.data.reader}
				<div class="grid gap-2">
					<PagesField
						bind:value={draft.fetch_ahead}
						id="profile-fetch-ahead"
						label={m.reader_fetch_ahead()}
						hint={m.reader_fetch_ahead_hint({ limit: limit.fetch_ahead, instance })}
						max={limit.fetch_ahead}
					/>
					{@render restoreButton('fetch_ahead')}
				</div>
				<div class="grid gap-2">
					<PagesField
						bind:value={draft.fetch_behind}
						id="profile-fetch-behind"
						label={m.reader_fetch_behind()}
						hint={m.reader_fetch_behind_hint({ limit: limit.fetch_behind, instance })}
						max={limit.fetch_behind}
					/>
					{@render restoreButton('fetch_behind')}
				</div>
			{/if}
			<fieldset class="grid gap-4">
				<legend class="mb-2 text-sm font-medium">{m.reader_popups()}</legend>
				{#each popupFields as field (field.setting)}
					<div class="grid gap-2">
						<SwitchField
							bind:checked={draft[field.setting]}
							id="profile-{field.setting}"
							label={field.label}
							hint={field.hint}
						/>
						{@render restoreButton(field.setting)}
					</div>
				{/each}
			</fieldset>
			<fieldset class="grid gap-4">
				<legend class="mb-2 text-sm font-medium">{m.reader_screen_readers()}</legend>
				<div class="grid gap-2">
					<SwitchField
						bind:checked={draft.announce_pages}
						id="profile-announce_pages"
						label={m.reader_announce_pages()}
						hint={m.reader_announce_pages_hint()}
					/>
					{@render restoreButton('announce_pages')}
				</div>
			</fieldset>
		</Tabs.Content>
	</Tabs.Root>

	{#if save.error}
		<Alert.Root variant="destructive">
			<Alert.Description class="whitespace-pre-line">
				{describe(save.error, instance, { 409: m.reader_profile_name_taken() })}
			</Alert.Description>
		</Alert.Root>
	{/if}

	<div class="flex flex-wrap items-center gap-3">
		<Button type="submit" disabled={(profile && !changed) || save.isPending}>
			{profile ? m.save() : m.reader_profile_create()}
		</Button>
		{#if oncancel}
			<Button variant="ghost" onclick={oncancel} disabled={save.isPending}>
				<SteadyLabel label={m.cancel()} />
			</Button>
		{/if}
		{#if customized.length > 0}
			<Button
				variant="outline"
				class="ms-auto"
				disabled={save.isPending}
				onclick={() => restore(customized)}
			>
				<SteadyLabel label={m.reader_restore_defaults()} />
			</Button>
		{/if}
	</div>
</form>
