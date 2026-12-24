<script lang="ts">
	import SteadyLabel from '#lib/components/steady-label.svelte';
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { createMutation, createQuery } from '@tanstack/svelte-query';
	import { ApiError, api, bodyOf } from '#lib/api/client.js';
	import { focusFirstInvalid } from '#lib/field-errors.js';
	import { describe } from '#lib/api/errors.js';
	import { serverQuery } from '#lib/api/queries.js';
	import * as Alert from '#lib/components/ui/alert/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as Card from '#lib/components/ui/card/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import { m } from '#lib/paraglide/messages.js';
	import { signIn } from '#lib/session.svelte.js';

	const server = createQuery(serverQuery);
	const instance = $derived(server.data?.name ?? 'lum');

	let username = $state('');
	let password = $state('');
	let form = $state<HTMLFormElement>();

	$effect(() => {
		if (server.data?.needs_setup && !server.data.local) {
			goto(resolve('/(auth)/setup'), { replaceState: true });
		}
	});

	const login = createMutation(() => ({
		mutationFn: () => bodyOf(api.POST('/auth/login', { body: { username, password } })),
		onSuccess: ({ token }: { token: string }) => {
			signIn(token);
			goto(resolve('/(app)'));
		}
	}));

	// A refused sign-in cannot say which of the two was wrong, so both fields
	// are in error and both are described by the message.
	const refused = $derived(login.error instanceof ApiError && login.error.status === 401);

	$effect(() => {
		if (login.error) {
			focusFirstInvalid(form);
		}
	});
</script>

<svelte:head>
	<title>{m.sign_in()} · {instance}</title>
</svelte:head>

{#if server.data?.local}
	<Card.Root>
		<Card.Header>
			<h1 class="text-xl leading-normal font-medium">{m.local_title()}</h1>
			<Card.Description>{m.local_description()}</Card.Description>
		</Card.Header>
	</Card.Root>
{:else}
	<Card.Root>
		<Card.Header>
			<h1 class="text-xl leading-normal font-medium">{m.sign_in()}</h1>
			<Card.Description>{m.sign_in_description()}</Card.Description>
		</Card.Header>
		<Card.Content>
			<form
				bind:this={form}
				class="grid gap-4"
				onsubmit={(event) => {
					event.preventDefault();
					login.mutate();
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
						required
						aria-invalid={refused ? true : undefined}
						aria-describedby={refused ? 'sign-in-error' : undefined}
					/>
				</div>
				<div class="grid gap-2">
					<Label for="password">{m.password()}</Label>
					<Input
						id="password"
						type="password"
						bind:value={password}
						autocomplete="current-password"
						required
						aria-invalid={refused ? true : undefined}
						aria-describedby={refused ? 'sign-in-error' : undefined}
					/>
				</div>
				{#if login.error}
					<Alert.Root variant="destructive">
						<Alert.Description id="sign-in-error">
							{describe(login.error, instance, { 401: m.sign_in_failed() })}
						</Alert.Description>
					</Alert.Root>
				{/if}
				<Button type="submit" disabled={login.isPending}>
					<SteadyLabel label={m.sign_in()} />
				</Button>
			</form>
		</Card.Content>
		{#if server.data?.registration === 'open'}
			<Card.Footer class="text-sm text-muted-foreground">
				{m.no_account()}&nbsp;<a class="underline" href={resolve('/(auth)/register')}>
					{m.create_account()}
				</a>
			</Card.Footer>
		{/if}
	</Card.Root>
{/if}
