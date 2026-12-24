<script lang="ts">
	import SteadyLabel from '#lib/components/steady-label.svelte';
	import FieldError from '#lib/components/field-error.svelte';
	import { describedBy, fieldErrorsOf, focusFirstInvalid } from '#lib/field-errors.js';
	import { createMutation, createQuery } from '@tanstack/svelte-query';
	import { Check, Copy } from '@lucide/svelte';
	import { api, bodyOf } from '#lib/api/client.js';
	import { describe } from '#lib/api/errors.js';
	import { queryClient, serverQuery } from '#lib/api/queries.js';
	import * as Alert from '#lib/components/ui/alert/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as Dialog from '#lib/components/ui/dialog/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import { linkFor } from '#lib/invitations.js';
	import { m } from '#lib/paraglide/messages.js';

	let { open = $bindable() }: { open: boolean } = $props();

	const server = createQuery(serverQuery);
	const instance = $derived(server.data?.name ?? 'lum');

	let label = $state('');
	let lastDay = $state('');
	let maxUses = $state<number | null>(null);
	let link = $state<string | null>(null);
	let copied = $state(false);

	$effect(() => {
		if (open) {
			label = '';
			lastDay = '';
			maxUses = null;
			link = null;
			copied = false;
			create.reset();
		}
	});

	const create = createMutation(() => ({
		mutationFn: () =>
			bodyOf(
				api.POST('/users/me/invitations', {
					body: {
						label: label.trim() || undefined,
						expires_at: lastDay ? endOf(lastDay) : undefined,
						max_uses: maxUses ?? undefined
					}
				})
			),
		onSuccess: (created: { token: string }) => {
			link = linkFor(created.token);
			queryClient.invalidateQueries({ queryKey: ['invitations'] });
		}
	}));

	let form = $state<HTMLFormElement>();
	const errors = $derived(fieldErrorsOf(create.error));

	// The link lasts through the chosen day where the user is.
	function endOf(day: string): string {
		const [year, month, date] = day.split('-').map(Number);
		return new Date(year, month - 1, date + 1).toISOString();
	}

	function today(): string {
		const now = new Date();
		const pad = (n: number) => String(n).padStart(2, '0');
		return `${now.getFullYear()}-${pad(now.getMonth() + 1)}-${pad(now.getDate())}`;
	}

	async function copy() {
		if (link) {
			await navigator.clipboard.writeText(link);
			copied = true;
		}
	}

	$effect(() => {
		if (create.error) {
			focusFirstInvalid(form);
		}
	});
</script>

<Dialog.Root bind:open>
	<Dialog.Content class="max-h-[calc(100dvh-2rem)] overflow-y-auto sm:max-w-lg">
		<Dialog.Header>
			<Dialog.Title>{m.invitation_new()}</Dialog.Title>
		</Dialog.Header>
		{#if link}
			<div class="grid gap-3">
				<Alert.Root>
					<Alert.Description>{m.invitation_created()}</Alert.Description>
				</Alert.Root>
				<div class="grid gap-2">
					<Label for="invitation-link">{m.invitation_link()}</Label>
					<div class="flex gap-2">
						<Input
							id="invitation-link"
							value={link}
							readonly
							class="font-mono text-xs"
							onfocus={(event) => event.currentTarget.select()}
						/>
						<Button variant="outline" onclick={copy}>
							{#if copied}<Check />{m.copied()}{:else}<Copy />{m.copy()}{/if}
						</Button>
					</div>
				</div>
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
					<Label for="invitation-label">{m.invitation_label()}</Label>
					<Input
						id="invitation-label"
						bind:value={label}
						maxlength={100}
						aria-describedby={describedBy(
							'invitation-label-hint',
							errors.label && 'invitation-label-error'
						)}
						aria-invalid={errors.label ? true : undefined}
					/>
					<FieldError id="invitation-label-error" message={errors.label} />
					<p id="invitation-label-hint" class="text-sm text-muted-foreground">
						{m.invitation_label_hint()}
					</p>
				</div>
				<div class="grid gap-2">
					<Label for="invitation-expires">{m.invitation_expires()}</Label>
					<Input
						id="invitation-expires"
						type="date"
						bind:value={lastDay}
						min={today()}
						aria-describedby={describedBy(
							'invitation-expires-hint',
							errors.expires_at && 'invitation-expires-error'
						)}
						aria-invalid={errors.expires_at ? true : undefined}
					/>
					<FieldError id="invitation-expires-error" message={errors.expires_at} />
					<p id="invitation-expires-hint" class="text-sm text-muted-foreground">
						{m.invitation_expires_hint()}
					</p>
				</div>
				<div class="grid gap-2">
					<Label for="invitation-uses">{m.invitation_max_uses()}</Label>
					<Input
						id="invitation-uses"
						type="number"
						bind:value={maxUses}
						min={1}
						step={1}
						aria-describedby={describedBy(
							'invitation-uses-hint',
							errors.max_uses && 'invitation-uses-error'
						)}
						aria-invalid={errors.max_uses ? true : undefined}
					/>
					<FieldError id="invitation-uses-error" message={errors.max_uses} />
					<p id="invitation-uses-hint" class="text-sm text-muted-foreground">
						{m.invitation_max_uses_hint()}
					</p>
				</div>
				{#if create.error && Object.keys(errors).length === 0}
					<Alert.Root variant="destructive">
						<Alert.Description class="whitespace-pre-line">
							{describe(create.error, instance, { 403: m.invitations_not_allowed({ instance }) })}
						</Alert.Description>
					</Alert.Root>
				{/if}
				<Dialog.Footer>
					<Button variant="ghost" onclick={() => (open = false)}>
						<SteadyLabel label={m.cancel()} />
					</Button>
					<Button type="submit" disabled={create.isPending}>
						<SteadyLabel label={m.invitation_create()} />
					</Button>
				</Dialog.Footer>
			</form>
		{/if}
	</Dialog.Content>
</Dialog.Root>
