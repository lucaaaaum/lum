<script lang="ts">
	import { afterNavigate, goto, preloadCode } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
	import { createQuery } from '@tanstack/svelte-query';
	import {
		BookOpen,
		Highlighter,
		Keyboard,
		Library,
		LogOut,
		Settings,
		UserPlus
	} from '@lucide/svelte';
	import { meQuery, mySettingsQuery, queryClient, serverQuery } from '#lib/api/queries.js';
	import AppearanceMenu from '#lib/components/appearance-menu.svelte';
	import ShortcutHelp from '#lib/components/shortcut-help.svelte';
	import ShortcutTooltip from '#lib/components/shortcut-tooltip.svelte';
	import { Button } from '#lib/components/ui/button/index.js';
	import { display, showBookView, showColorScheme, showTheme } from '#lib/display.svelte.js';
	import { mayInvite } from '#lib/invitations.js';
	import { rememberAccountLanguage, showChosenLanguage } from '#lib/language.js';
	import { m } from '#lib/paraglide/messages.js';
	import { session, signOut } from '#lib/session.svelte.js';
	import {
		type Action,
		type Place,
		ariaKeys,
		preferences,
		pressShortcut,
		shortcut
	} from '#lib/shortcuts.svelte.js';
	import type { LayoutProps } from './$types';

	let { children }: LayoutProps = $props();

	const server = createQuery(serverQuery);
	const me = createQuery(() => ({ ...meQuery(), enabled: session.token !== null }));
	const settings = createQuery(() => ({ ...mySettingsQuery(), enabled: session.token !== null }));
	const links: { href: string; label: string; icon: typeof BookOpen; action?: Action }[] = $derived(
		[
			{
				href: resolve('/(app)/documents'),
				label: m.documents(),
				icon: BookOpen,
				action: 'go_documents'
			},
			{ href: resolve('/(app)/shelves'), label: m.shelves(), icon: Library, action: 'go_shelves' },
			{
				href: resolve('/(app)/annotation-collections'),
				label: m.annotations_highlights(),
				icon: Highlighter,
				action: 'go_groups'
			},
			...(server.data &&
			!server.data.local &&
			me.data &&
			mayInvite(server.data.registration, me.data.role)
				? [{ href: resolve('/(app)/invitations'), label: m.invitations(), icon: UserPlus }]
				: []),
			{
				href: resolve('/(app)/settings'),
				label: m.settings(),
				icon: Settings,
				action: 'go_settings'
			}
		]
	);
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
			preferences.singleKey = settings.data.single_key_shortcuts;
			preferences.keys = settings.data.shortcut_keys as typeof preferences.keys;
			display.motion = settings.data.motion;
			showTheme(settings.data.theme);
			showColorScheme(settings.data.color_scheme);
			showBookView(settings.data.book_view);
		}
	});

	// Once the first screen is drawn, the code of those a tap away comes on its
	// own, so on a slow network the tap waits only for what they show.
	let screensAhead = false;
	afterNavigate(() => {
		if (screensAhead) {
			return;
		}
		screensAhead = true;
		const ahead = [
			'/(app)/documents',
			'/(app)/documents/[document_id]',
			'/(app)/documents/[document_id]/read',
			'/(app)/shelves',
			'/(app)/annotation-collections',
			'/(app)/settings'
		] as const;
		setTimeout(() => ahead.forEach((screen) => preloadCode(screen).catch(() => {})), 1500);
	});

	let helpOpen = $state(false);
	const place: Place = $derived(
		immersive ? 'reader' : page.route.id === '/(app)/documents' ? 'documents' : 'everywhere'
	);

	$effect(() => shortcut('help', () => (helpOpen = true)));
	$effect(() =>
		shortcut('search', async () => {
			if (page.route.id !== '/(app)/documents') {
				await goto(resolve('/(app)/documents'));
			}
			document.getElementById('document-search')?.focus();
		})
	);
	$effect(() => shortcut('go_documents', () => goto(resolve('/(app)/documents'))));
	$effect(() => shortcut('go_shelves', () => goto(resolve('/(app)/shelves'))));
	$effect(() => shortcut('go_groups', () => goto(resolve('/(app)/annotation-collections'))));
	$effect(() => shortcut('go_settings', () => goto(resolve('/(app)/settings'))));

	function pressed(event: KeyboardEvent) {
		if (!event.defaultPrevented && session.token && pressShortcut(event)) {
			event.preventDefault();
		}
	}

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

<svelte:window onkeydown={pressed} />
<ShortcutHelp bind:open={helpOpen} {place} />

{#if session.token && immersive}
	{@render children()}
{:else if session.token}
	<div data-slot="app-frame" class="flex min-h-svh flex-col">
		<header data-slot="app-bar" class="border-b">
			<div
				class="mx-auto flex h-(--bar-height) max-w-5xl items-center justify-between gap-x-4 px-4 max-sm:gap-x-2 short:max-sm:h-auto short:max-sm:flex-wrap"
			>
				<a
					href={resolve('/(app)/documents')}
					class="flex h-12 min-w-12 flex-1 items-center font-semibold"
				>
					<span data-slot="app-name" class="truncate">{server.data?.name ?? 'lum'}</span>
				</a>
				<!-- On a phone the links are a bar at the foot of the screen, in the thumb's
				reach. Where a window that narrow is also short, as a page zoomed to 400%
				is, the bar stays under the name instead of covering the page (WCAG 1.4.10). -->
				<nav data-slot="app-nav" class="flex items-center text-sm sm:shrink-0 sm:gap-1">
					{#each links as link (link.href)}
						{#snippet anchor(hint: Record<string, unknown>)}
							<a
								{...hint}
								href={link.href}
								data-slot="nav-link"
								class="flex h-8 items-center justify-center rounded-md px-2 text-muted-foreground hover:text-foreground aria-[current=page]:font-medium aria-[current=page]:text-foreground"
								aria-current={link.href === current ? 'page' : undefined}
							>
								<link.icon class="size-5 sm:hidden" aria-hidden="true" />
								<span class="same-width" data-label={link.label}>{link.label}</span>
							</a>
						{/snippet}
						{#if link.action}
							<ShortcutTooltip action={link.action} label={link.label} trigger={anchor} />
						{:else}
							{@render anchor({})}
						{/if}
					{/each}
				</nav>
				<AppearanceMenu />
				<ShortcutTooltip action="help" label={m.shortcuts()}>
					{#snippet trigger(hint)}
						<Button
							{...hint}
							variant="ghost"
							size="icon-sm"
							class="max-sm:hidden"
							aria-label={m.shortcuts()}
							aria-keyshortcuts={ariaKeys('help')}
							onclick={() => (helpOpen = true)}
						>
							<Keyboard aria-hidden="true" />
						</Button>
					{/snippet}
				</ShortcutTooltip>
				{#if server.data && !server.data.local}
					<Button variant="outline" size="sm" onclick={signOut} aria-label={m.sign_out()}>
						<LogOut class="sm:hidden" aria-hidden="true" />
						<span data-label={m.sign_out()} class="same-width hidden flex-col sm:flex">
							{m.sign_out()}
						</span>
					</Button>
				{/if}
			</div>
		</header>
		<main id="content" data-slot="app-main" class="mx-auto w-full max-w-5xl flex-1 p-4">
			{@render children()}
		</main>
	</div>
{/if}
