<script lang="ts">
	import { createMutation, createQuery } from '@tanstack/svelte-query';
	import { api, bodyOf } from '#lib/api/client.js';
	import { describe } from '#lib/api/errors.js';
	import { queryClient, serverQuery } from '#lib/api/queries.js';
	import CopyField from '#lib/components/copy-field.svelte';
	import FieldError from '#lib/components/field-error.svelte';
	import SteadyLabel from '#lib/components/steady-label.svelte';
	import * as Alert from '#lib/components/ui/alert/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as Dialog from '#lib/components/ui/dialog/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import { endOf, today } from '#lib/days.js';
	import { describedBy, fieldErrorsOf, focusFirstInvalid } from '#lib/field-errors.js';
	import { m } from '#lib/paraglide/messages.js';
	import { claudeCodeCommand } from '#lib/personal-tokens.js';

	let { open = $bindable() }: { open: boolean } = $props();

	const server = createQuery(serverQuery);
	const instance = $derived(server.data?.name ?? 'lum');

	let label = $state('');
	let lastDay = $state('');
	let secret = $state<string | null>(null);

	$effect(() => {
		if (open) {
			label = 'Claude Code';
			lastDay = '';
			secret = null;
			create.reset();
		}
	});

	const create = createMutation(() => ({
		mutationFn: () =>
			bodyOf(
				api.POST('/users/me/personal-tokens', {
					body: { label: label.trim(), expires_at: lastDay ? endOf(lastDay) : undefined }
				})
			),
		onSuccess: (created: { secret: string }) => {
			secret = created.secret;
			queryClient.invalidateQueries({ queryKey: ['personal-tokens'] });
		}
	}));

	let form = $state<HTMLFormElement>();
	const errors = $derived(fieldErrorsOf(create.error));

	$effect(() => {
		if (create.error) {
			focusFirstInvalid(form);
		}
	});
</script>

<Dialog.Root bind:open>
	<Dialog.Content class="max-h-[calc(100dvh-2rem)] overflow-y-auto sm:max-w-lg">
		<Dialog.Header>
			<Dialog.Title>{m.personal_token_new()}</Dialog.Title>
		</Dialog.Header>
		{#if secret}
			<div class="grid grid-cols-[minmax(0,1fr)] gap-4">
				<Alert.Root>
					<Alert.Description>{m.personal_token_created()}</Alert.Description>
				</Alert.Root>
				<CopyField
					id="personal-token-command"
					label={m.personal_token_command()}
					value={claudeCodeCommand(secret)}
				/>
				<CopyField id="personal-token-secret" label={m.personal_token_secret()} value={secret} />
				<Dialog.Footer>
					<Button onclick={() => (open = false)}><SteadyLabel label={m.done()} /></Button>
				</Dialog.Footer>
			</div>
		{:else}
			<form
				bind:this={form}
				class="grid gap-5"
				onsubmit={(event) => {
					event.preventDefault();
					create.mutate();
				}}
			>
				<div class="grid gap-2">
					<Label for="personal-token-label">{m.name()}</Label>
					<Input
						id="personal-token-label"
						bind:value={label}
						required
						pattern=".*\S.*"
						maxlength={100}
						aria-describedby={describedBy(
							'personal-token-label-hint',
							errors.label && 'personal-token-label-error'
						)}
						aria-invalid={errors.label ? true : undefined}
					/>
					<FieldError id="personal-token-label-error" message={errors.label} />
					<p id="personal-token-label-hint" class="text-sm text-muted-foreground">
						{m.personal_token_label_hint()}
					</p>
				</div>
				<div class="grid gap-2">
					<Label for="personal-token-expires">{m.invitation_expires()}</Label>
					<Input
						id="personal-token-expires"
						type="date"
						bind:value={lastDay}
						min={today()}
						aria-describedby={describedBy(
							'personal-token-expires-hint',
							errors.expires_at && 'personal-token-expires-error'
						)}
						aria-invalid={errors.expires_at ? true : undefined}
					/>
					<FieldError id="personal-token-expires-error" message={errors.expires_at} />
					<p id="personal-token-expires-hint" class="text-sm text-muted-foreground">
						{m.personal_token_expires_hint()}
					</p>
				</div>
				{#if create.error && Object.keys(errors).length === 0}
					<Alert.Root variant="destructive">
						<Alert.Description class="whitespace-pre-line">
							{describe(create.error, instance)}
						</Alert.Description>
					</Alert.Root>
				{/if}
				<Dialog.Footer>
					<Button variant="ghost" onclick={() => (open = false)}>
						<SteadyLabel label={m.cancel()} />
					</Button>
					<Button type="submit" disabled={create.isPending}>
						<SteadyLabel label={m.personal_token_create()} />
					</Button>
				</Dialog.Footer>
			</form>
		{/if}
	</Dialog.Content>
</Dialog.Root>
