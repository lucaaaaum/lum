<script lang="ts">
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { createMutation } from '@tanstack/svelte-query';
	import { api, bodyOf } from '#lib/api/client.js';
	import { describe } from '#lib/api/errors.js';
	import { queryClient } from '#lib/api/queries.js';
	import * as Alert from '#lib/components/ui/alert/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import FieldError from '#lib/components/field-error.svelte';
	import { describedBy, fieldErrorsOf, focusFirstInvalid } from '#lib/field-errors.js';
	import { m } from '#lib/paraglide/messages.js';
	import { signIn } from '#lib/session.svelte.js';

	let {
		instance,
		submitLabel,
		invitation
	}: {
		instance: string;
		submitLabel: string;
		/** The secret of the invitation link the account comes through. */
		invitation?: string;
	} = $props();

	let username = $state('');
	let password = $state('');
	let name = $state('');
	let form = $state<HTMLFormElement>();

	const register = createMutation(() => ({
		mutationFn: async () => {
			await bodyOf(
				api.POST('/auth/register', {
					body: { username, password, name: name.trim() || undefined, invitation }
				})
			);
			const { token } = await bodyOf(api.POST('/auth/login', { body: { username, password } }));
			return token;
		},
		onSuccess: (token: string) => {
			signIn(token);
			queryClient.invalidateQueries({ queryKey: ['server'] });
			goto(resolve('/(app)'));
		}
	}));

	const errors = $derived(fieldErrorsOf(register.error, { 409: { username: m.username_taken() } }));

	$effect(() => {
		if (register.error) {
			focusFirstInvalid(form);
		}
	});
</script>

<form
	bind:this={form}
	class="grid gap-4"
	onsubmit={(event) => {
		event.preventDefault();
		register.mutate();
	}}
>
	<div class="grid gap-2">
		<Label for="username">{m.username()}</Label>
		<Input
			id="username"
			bind:value={username}
			autocomplete="username"
			autocapitalize="none"
			spellcheck={false}
			maxlength={100}
			required
			aria-invalid={errors.username ? true : undefined}
			aria-describedby={describedBy(errors.username && 'username-error')}
		/>
		<FieldError id="username-error" message={errors.username} />
	</div>
	<div class="grid gap-2">
		<Label for="password">{m.password()}</Label>
		<Input
			id="password"
			type="password"
			bind:value={password}
			autocomplete="new-password"
			minlength={15}
			maxlength={256}
			aria-describedby={describedBy('password-hint', errors.password && 'password-error')}
			aria-invalid={errors.password ? true : undefined}
			required
		/>
		<p id="password-hint" class="text-sm text-muted-foreground">{m.password_hint()}</p>
		<FieldError id="password-error" message={errors.password} />
	</div>
	<div class="grid gap-2">
		<Label for="name">{m.name()}</Label>
		<Input
			id="name"
			bind:value={name}
			autocomplete="name"
			maxlength={500}
			aria-describedby={describedBy('name-hint', errors.name && 'name-error')}
			aria-invalid={errors.name ? true : undefined}
		/>
		<p id="name-hint" class="text-sm text-muted-foreground">{m.name_hint()}</p>
		<FieldError id="name-error" message={errors.name} />
	</div>
	{#if register.error && Object.keys(errors).length === 0}
		<Alert.Root variant="destructive">
			<Alert.Description class="whitespace-pre-line">
				{describe(register.error, instance, {
					403: invitation ? m.invitation_invalid() : m.registration_closed({ instance }),
					429: m.invitation_too_many()
				})}
			</Alert.Description>
		</Alert.Root>
	{/if}
	<Button type="submit" disabled={register.isPending}>{submitLabel}</Button>
</form>
