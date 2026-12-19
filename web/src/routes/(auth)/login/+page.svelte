<script lang="ts">
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { createMutation, createQuery } from '@tanstack/svelte-query';
	import { api, bodyOf } from '#lib/api/client.js';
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

	$effect(() => {
		if (server.data?.needs_setup) {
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
</script>

<svelte:head>
	<title>{m.sign_in()} · {instance}</title>
</svelte:head>

<Card.Root>
	<Card.Header>
		<Card.Title class="text-xl">{instance}</Card.Title>
		<Card.Description>{m.sign_in_description()}</Card.Description>
	</Card.Header>
	<Card.Content>
		<form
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
				/>
			</div>
			{#if login.error}
				<Alert.Root variant="destructive">
					<Alert.Description>
						{describe(login.error, instance, { 401: m.sign_in_failed() })}
					</Alert.Description>
				</Alert.Root>
			{/if}
			<Button type="submit" disabled={login.isPending}>{m.sign_in()}</Button>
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
