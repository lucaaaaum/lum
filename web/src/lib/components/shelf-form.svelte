<script lang="ts">
	import SteadyLabel from '#lib/components/steady-label.svelte';
	import { createMutation, createQuery } from '@tanstack/svelte-query';
	import { api, bodyOf } from '#lib/api/client.js';
	import { describe } from '#lib/api/errors.js';
	import { meQuery, serverQuery } from '#lib/api/queries.js';
	import ChoiceField from '#lib/components/choice-field.svelte';
	import SwitchField from '#lib/components/switch-field.svelte';
	import * as Alert from '#lib/components/ui/alert/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as Dialog from '#lib/components/ui/dialog/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import { Textarea } from '#lib/components/ui/textarea/index.js';
	import FieldError from '#lib/components/field-error.svelte';
	import { describedBy, fieldErrorsOf, focusFirstInvalid } from '#lib/field-errors.js';
	import { m } from '#lib/paraglide/messages.js';
	import { type Shelf, remember } from '#lib/shelves.js';

	let {
		open = $bindable(),
		shelf,
		defaultVisibility = 'private',
		onsaved
	}: {
		open: boolean;
		/** The shelf to change; a new one is created without it. */
		shelf?: Shelf;
		defaultVisibility?: Shelf['visibility'];
		onsaved?: (shelf: Shelf) => void;
	} = $props();

	const server = createQuery(serverQuery);
	const instanceName = $derived(server.data?.name ?? 'lum');
	const me = createQuery(meQuery);

	let name = $state('');
	let description = $state('');
	let visibility = $state<Shelf['visibility']>('private');
	let instance = $state(false);
	let form = $state<HTMLFormElement>();

	$effect(() => {
		if (open) {
			name = shelf?.name ?? '';
			description = shelf?.description ?? '';
			visibility = shelf?.visibility ?? defaultVisibility;
			instance = false;
			save.reset();
		}
	});

	const forInstance = $derived(shelf ? shelf.instance : instance);

	const save = createMutation(() => ({
		mutationFn: () =>
			shelf
				? bodyOf(
						api.PATCH('/shelves/{shelf_id}', {
							params: { path: { shelf_id: shelf.id } },
							body: { name, description, ...(shelf.instance ? {} : { visibility }) }
						})
					)
				: bodyOf(
						api.POST('/shelves', {
							body: { name, description, ...(instance ? { instance } : { visibility }) }
						})
					),
		onSuccess: async (saved: Shelf) => {
			await remember(saved);
			open = false;
			onsaved?.(saved);
		}
	}));

	const errors = $derived(fieldErrorsOf(save.error));

	$effect(() => {
		if (save.error) {
			focusFirstInvalid(form);
		}
	});
</script>

<Dialog.Root bind:open>
	<Dialog.Content class="max-h-[calc(100dvh-2rem)] overflow-y-auto sm:max-w-lg">
		<Dialog.Header>
			<Dialog.Title>{shelf ? m.shelf_edit() : m.shelf_new()}</Dialog.Title>
		</Dialog.Header>
		<form
			bind:this={form}
			class="grid gap-5"
			onsubmit={(event) => {
				event.preventDefault();
				save.mutate();
			}}
		>
			<div class="grid gap-2">
				<Label for="shelf-name">{m.shelf_name()}</Label>
				<Input
					id="shelf-name"
					bind:value={name}
					maxlength={100}
					required
					aria-invalid={errors.name ? true : undefined}
					aria-describedby={describedBy(errors.name && 'shelf-name-error')}
				/>
				<FieldError id="shelf-name-error" message={errors.name} />
			</div>
			<div class="grid gap-2">
				<Label for="shelf-description">{m.description()}</Label>
				<Textarea
					id="shelf-description"
					bind:value={description}
					maxlength={4000}
					rows={3}
					aria-invalid={errors.description ? true : undefined}
					aria-describedby={describedBy(errors.description && 'shelf-description-error')}
				/>
				<FieldError id="shelf-description-error" message={errors.description} />
			</div>
			{#if !shelf && me.data?.role === 'admin'}
				<SwitchField
					bind:checked={instance}
					id="shelf-instance"
					label={m.shelf_instance()}
					hint={m.shelf_instance_hint({ instance: instanceName })}
				/>
			{/if}
			{#if !forInstance}
				<ChoiceField
					bind:value={visibility}
					name="shelf-visibility"
					legend={m.visibility()}
					options={[
						{ value: 'private', label: m.visibility_private(), hint: m.shelf_private_hint() },
						{
							value: 'public',
							label: m.visibility_public(),
							hint: m.shelf_public_hint({ instance: instanceName })
						}
					]}
				/>
			{/if}
			{#if save.error && Object.keys(errors).length === 0}
				<Alert.Root variant="destructive">
					<Alert.Description class="whitespace-pre-line">
						{describe(save.error, instanceName, { 403: m.shelf_not_yours() })}
					</Alert.Description>
				</Alert.Root>
			{/if}
			<Dialog.Footer>
				<Button variant="ghost" onclick={() => (open = false)}>
					<SteadyLabel label={m.cancel()} />
				</Button>
				<Button type="submit" disabled={save.isPending || name.trim() === ''}>
					{shelf ? m.save() : m.shelf_create()}
				</Button>
			</Dialog.Footer>
		</form>
	</Dialog.Content>
</Dialog.Root>
