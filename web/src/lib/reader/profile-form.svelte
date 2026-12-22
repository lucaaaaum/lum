<script lang="ts">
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
	import ChoiceField from '#lib/components/choice-field.svelte';
	import PagesField from '#lib/components/pages-field.svelte';
	import StepperField from '#lib/components/stepper-field.svelte';
	import SwitchField from '#lib/components/switch-field.svelte';
	import * as Alert from '#lib/components/ui/alert/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import * as Tabs from '#lib/components/ui/tabs/index.js';
	import { m } from '#lib/paraglide/messages.js';
	import ColumnsField from './columns-field.svelte';
	import FlowField from './flow-field.svelte';
	import { fontFamily, textSizeOf } from './typography.js';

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

	function draftOf(profile: Profile | undefined) {
		return {
			name: profile?.name ?? m.reader_profile_default_name(),
			flow: profile?.flow.value ?? ('paged' as const),
			wheel_paging: profile?.wheel_paging.value ?? ('forward' as const),
			column_count: profile?.column_count.value ?? 2,
			font_size: profile?.font_size.value ?? 100,
			line_height: profile?.line_height.value ?? 1.5,
			fetch_ahead: profile?.fetch_ahead.value,
			fetch_behind: profile?.fetch_behind.value,
			note_popups: profile?.note_popups.value ?? true,
			link_popups: profile?.link_popups.value ?? true,
			external_link_popups: profile?.external_link_popups.value ?? true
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

	const popups = ['note_popups', 'link_popups', 'external_link_popups'] as const;

	// Only what the user changed is sent, so a profile keeps following the
	// defaults for everything else. A new profile always takes the flow chosen
	// for it, since choosing one is what creating a profile asks.
	function changesOf(): Changes {
		const changes: Changes = {};
		if (!profile || draft.name.trim() !== profile.name) {
			changes.name = draft.name.trim();
		}
		if (!profile || draft.flow !== profile.flow.value) {
			changes.flow = draft.flow;
		}
		if (draft.wheel_paging !== (profile?.wheel_paging.value ?? 'forward')) {
			changes.wheel_paging = draft.wheel_paging;
		}
		if (draft.column_count !== (profile?.column_count.value ?? 2)) {
			changes.column_count = draft.column_count;
		}
		if (draft.font_size !== (profile?.font_size.value ?? 100)) {
			changes.font_size = Math.round(draft.font_size);
		}
		if (draft.line_height !== (profile?.line_height.value ?? 1.5)) {
			changes.line_height = draft.line_height;
		}
		if (draft.fetch_ahead !== undefined && draft.fetch_ahead !== inherited.fetch_ahead) {
			changes.fetch_ahead = draft.fetch_ahead;
		}
		if (draft.fetch_behind !== undefined && draft.fetch_behind !== inherited.fetch_behind) {
			changes.fetch_behind = draft.fetch_behind;
		}
		for (const popup of popups) {
			if (draft[popup] !== (profile?.[popup].value ?? true)) {
				changes[popup] = draft[popup];
			}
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
			? (
					[
						'flow',
						'wheel_paging',
						'column_count',
						'font_size',
						'line_height',
						'fetch_ahead',
						'fetch_behind',
						...popups
					] as const
				).filter((setting) => profile[setting].customized)
			: []
	);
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
				{m.reader_restore_default()}
			</Button>
		{:else}
			<p class="text-sm text-muted-foreground">{m.reader_setting_not_customized()}</p>
		{/if}
	{/if}
{/snippet}

{#snippet essentials()}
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
	{#if draft.flow === 'paged'}
		<div class="grid gap-2">
			<ColumnsField
				bind:value={draft.column_count}
				name="profile-columns"
				fontSize={draft.font_size}
			/>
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
		</div>
		<p
			class="max-h-48 overflow-hidden rounded-lg border bg-[#f8f2e6] p-4 break-words text-[#221e19]"
			style:font-family={fontFamily}
			style:font-size="{textSizeOf(draft.font_size)}rem"
			style:line-height={draft.line_height}
		>
			{m.reader_text_sample()}
		</p>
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
			{@render essentials()}
		</Tabs.Content>
		<Tabs.Content value="advanced" class="grid gap-6 pt-4">
			{@render essentials()}
			{#if draft.flow === 'paged'}
				<div class="grid gap-2">
					<ChoiceField
						bind:value={draft.wheel_paging}
						name="profile-wheel-paging"
						legend={m.reader_wheel_paging()}
						description={m.reader_wheel_paging_hint()}
						options={wheelOptions}
					/>
					{@render restoreButton('wheel_paging')}
				</div>
			{/if}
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
			<Button variant="ghost" onclick={oncancel} disabled={save.isPending}>{m.cancel()}</Button>
		{/if}
		{#if customized.length > 0}
			<Button
				variant="outline"
				class="ms-auto"
				disabled={save.isPending}
				onclick={() => restore(customized)}
			>
				{m.reader_restore_defaults()}
			</Button>
		{/if}
	</div>
</form>
