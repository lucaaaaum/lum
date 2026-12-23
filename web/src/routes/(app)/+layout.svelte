<script lang="ts">
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
	import { createQuery } from '@tanstack/svelte-query';
	import { LogOut } from '@lucide/svelte';
	import { meQuery, mySettingsQuery, queryClient, serverQuery } from '#lib/api/queries.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { mayInvite } from '#lib/invitations.js';
	import { rememberAccountLanguage, showChosenLanguage } from '#lib/language.js';
	import { m } from '#lib/paraglide/messages.js';
	import { session, signOut } from '#lib/session.svelte.js';
	import type { LayoutProps } from './$types';

	let { children }: LayoutProps = $props();

	const server = createQuery(serverQuery);
	const me = createQuery(() => ({ ...meQuery(), enabled: session.token !== null }));
	const settings = createQuery(() => ({ ...mySettingsQuery(), enabled: session.token !== null }));
	const links = $derived([
		{ href: resolve('/(app)/documents'), label: m.documents() },
		{ href: resolve('/(app)/shelves'), label: m.shelves() },
		{ href: resolve('/(app)/annotation-collections'), label: m.annotations_highlights() },
		...(server.data && me.data && mayInvite(server.data.registration, me.data.role)
			? [{ href: resolve('/(app)/invitations'), label: m.invitations() }]
			: []),
		{ href: resolve('/(app)/settings'), label: m.settings() },
		...(me.data?.role === 'admin'
			? [
					{ href: resolve('/(app)/settings/accounts'), label: m.accounts() },
					{ href: resolve('/(app)/settings/system'), label: m.system() }
				]
			: [])
	]);
	// The reader takes the whole screen, with bars of its own.
	const immersive = $derived(page.route.id === '/(app)/documents/[document_id]/read');
	const current = $derived(
		links
			.map((link) => link.href)
			.filter((href) => page.url.pathname === href || page.url.pathname.startsWith(href + '/'))
			.sort((a, b) => b.length - a.length)[0]
	);

	$effect(() => {
		if (settings.data) {
			rememberAccountLanguage(settings.data.interface_language);
		}
	});

	// Signing out, or a token lum refuses, ends the session: what the cache
	// holds belongs to that user and must not reach the next one, and the
	// screens for signed-out users speak the device's language.
	$effect(() => {
		if (!session.token) {
			queryClient.removeQueries({ predicate: (query) => query.queryKey[0] !== 'server' });
			goto(resolve('/(auth)/login'), { replaceState: true }).then(showChosenLanguage);
		}
	});
</script>

{#if session.token && immersive}
	{@render children()}
{:else if session.token}
	<div class="flex min-h-svh flex-col">
		<header class="border-b">
			<div
				class="mx-auto flex max-w-5xl flex-wrap items-center justify-between gap-x-4 px-4 sm:h-14 sm:flex-nowrap"
			>
				<a href={resolve('/(app)/documents')} class="min-w-12 flex-1 truncate py-3 font-semibold">
					{server.data?.name ?? 'lum'}
				</a>
				<!-- On a phone the links take lines of their own, wrapping rather than
				scrolling sideways (WCAG 1.4.10). -->
				<nav
					class="order-last -mx-2 flex w-[calc(100%+1rem)] flex-wrap items-center gap-0.5 pb-2 text-sm sm:order-none sm:mx-0 sm:w-auto sm:shrink-0 sm:flex-nowrap sm:gap-3 sm:pb-0"
				>
					{#each links as link (link.href)}
						<a
							href={link.href}
							class="rounded-md px-2 py-1 text-muted-foreground hover:text-foreground aria-[current=page]:font-medium aria-[current=page]:text-foreground"
							aria-current={link.href === current ? 'page' : undefined}
						>
							{link.label}
						</a>
					{/each}
				</nav>
				<Button variant="outline" size="sm" onclick={signOut} aria-label={m.sign_out()}>
					<LogOut class="sm:hidden" aria-hidden="true" />
					<span class="hidden sm:inline">{m.sign_out()}</span>
				</Button>
			</div>
		</header>
		<main id="content" class="mx-auto w-full max-w-5xl flex-1 p-4">
			{@render children()}
		</main>
	</div>
{/if}
