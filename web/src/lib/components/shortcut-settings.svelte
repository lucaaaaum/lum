<script lang="ts">
	import SteadyLabel from '#lib/components/steady-label.svelte';
	import { Keyboard } from '@lucide/svelte';
	import { createMutation, createQuery } from '@tanstack/svelte-query';
	import { api, bodyOf } from '#lib/api/client.js';
	import { describe } from '#lib/api/errors.js';
	import { mySettingsQuery, queryClient, serverQuery } from '#lib/api/queries.js';
	import { announce, announced } from '#lib/announcer.svelte.js';
	import Panel from '#lib/components/panel.svelte';
	import SwitchField from '#lib/components/switch-field.svelte';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as Dialog from '#lib/components/ui/dialog/index.js';
	import { m } from '#lib/paraglide/messages.js';
	import {
		type Action,
		actions,
		keyOf,
		keysOf,
		preferences,
		readable,
		shownKeys
	} from '#lib/shortcuts.svelte.js';

	const server = createQuery(serverQuery);
	const instance = $derived(server.data?.name ?? 'lum');

	let singleKey = $state(preferences.singleKey);
	$effect(() => {
		singleKey = preferences.singleKey;
	});

	let open = $state(false);
	let recording = $state<Action>();
	let taken = $state<{ action: Action; by: Action }>();

	const save = createMutation(() => ({
		mutationFn: (body: {
			single_key_shortcuts?: boolean;
			shortcut_keys?: Partial<Record<Action, string>>;
		}) => bodyOf(api.PATCH('/users/me/settings', { body })),
		onSuccess: (saved) => {
			queryClient.setQueryData(mySettingsQuery().queryKey, saved);
			announce(m.saved());
		}
	}));

	// Only keys that differ from the default are kept, so a later change of a
	// default reaches every user who never changed that action.
	function keep(action: Action, keys: string | undefined) {
		const chosen: Partial<Record<Action, string>> = { ...preferences.keys };
		if (keys === undefined || keys === actions[action].keys) {
			delete chosen[action];
		} else {
			chosen[action] = keys;
		}
		save.mutate({ shortcut_keys: chosen });
	}

	// An action that works where another does may not take its keys.
	function holderOf(keys: string, action: Action): Action | undefined {
		const where = actions[action].where;
		return (Object.keys(actions) as Action[]).find(
			(other) =>
				other !== action &&
				keysOf(other) === keys &&
				(where === 'everywhere' ||
					actions[other].where === 'everywhere' ||
					actions[other].where === where)
		);
	}

	function pressed(event: KeyboardEvent, action: Action) {
		if (recording !== action || ['Shift', 'Control', 'Alt', 'Meta', 'Tab'].includes(event.key)) {
			return;
		}
		event.preventDefault();
		event.stopPropagation();
		recording = undefined;
		if (event.key === 'Escape') {
			return;
		}
		const keys = keyOf(event);
		const by = holderOf(keys, action);
		taken = by ? { action, by } : undefined;
		if (!by) {
			keep(action, keys);
		}
	}

	function record(action: Action) {
		taken = undefined;
		recording = action;
		announce(m.shortcut_recording());
	}
</script>

<Panel>
	<div class="flex flex-wrap items-center justify-between gap-4">
		<div class="grid gap-1">
			<h2 class="text-lg font-medium">{m.shortcuts()}</h2>
			<p class="text-sm text-muted-foreground">{m.shortcuts_settings_hint()}</p>
		</div>
		<Button variant="outline" onclick={() => (open = true)}>
			<Keyboard aria-hidden="true" /><SteadyLabel label={m.shortcuts_customize()} />
		</Button>
	</div>
</Panel>

<Dialog.Root bind:open>
	<Dialog.Content
		class="max-h-[calc(100dvh-2rem)] grid-cols-[minmax(0,1fr)] overflow-y-auto sm:max-w-lg"
	>
		<Dialog.Header>
			<Dialog.Title class="text-lg font-semibold">{m.shortcuts()}</Dialog.Title>
		</Dialog.Header>
		<SwitchField
			bind:checked={
				() => singleKey,
				(checked) => {
					singleKey = checked;
					save.mutate({ single_key_shortcuts: checked });
				}
			}
			id="single-key-shortcuts"
			label={m.shortcuts_single_key()}
			hint={m.shortcuts_single_key_hint()}
		/>
		<table class="w-full text-sm">
			<thead class="sr-only">
				<tr>
					<th scope="col">{m.shortcut_column_action()}</th>
					<th scope="col">{m.shortcut_column_keys()}</th>
					<td></td>
				</tr>
			</thead>
			<tbody class="divide-y">
				{#each Object.keys(actions) as Action[] as action (action)}
					{@const label = actions[action].label()}
					<tr>
						<th scope="row" class="py-2 pe-3 text-left font-normal">{label}</th>
						<td class="py-2 pe-3">
							<kbd
								class={[
									'rounded border bg-muted px-1.5 py-0.5 font-sans text-xs',
									!shownKeys(action) && 'line-through'
								]}
							>
								{readable(keysOf(action))}
							</kbd>
						</td>
						<td class="py-2">
							<div class="flex flex-wrap justify-end gap-1">
								<Button
									variant={recording === action ? 'default' : 'outline'}
									size="sm"
									aria-label={recording === action
										? m.shortcut_recording_label({ action: label })
										: m.shortcut_change_label({ action: label })}
									disabled={save.isPending}
									onclick={() => record(action)}
									onkeydown={(event) => pressed(event, action)}
									onblur={() => recording === action && (recording = undefined)}
								>
									{recording === action ? m.shortcut_recording() : m.shortcut_change()}
								</Button>
								{#if preferences.keys[action] !== undefined}
									<Button
										variant="ghost"
										size="sm"
										aria-label={m.shortcut_reset_label({ action: label })}
										disabled={save.isPending}
										onclick={() => keep(action, undefined)}
									>
										<SteadyLabel label={m.shortcut_reset()} />
									</Button>
								{/if}
							</div>
						</td>
					</tr>
					{#if taken?.action === action}
						<tr>
							<td
								colspan="3"
								class="pb-2 text-sm text-destructive"
								{@attach announced('assertive')}
							>
								{m.shortcut_taken({ action: actions[taken.by].label() })}
							</td>
						</tr>
					{/if}
				{/each}
			</tbody>
		</table>
		{#if Object.keys(preferences.keys).length > 0}
			<Button
				variant="outline"
				class="justify-self-start"
				disabled={save.isPending}
				onclick={() => save.mutate({ shortcut_keys: {} })}
			>
				<SteadyLabel label={m.shortcuts_reset_all()} />
			</Button>
		{/if}
		{#if save.error}
			<p class="text-sm text-destructive" {@attach announced('assertive')}>
				{describe(save.error, instance)}
			</p>
		{/if}
	</Dialog.Content>
</Dialog.Root>
