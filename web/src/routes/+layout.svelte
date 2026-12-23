<script lang="ts">
	import './layout.css';
	import { afterNavigate } from '$app/navigation';
	import { QueryClientProvider } from '@tanstack/svelte-query';
	import { Tooltip } from 'bits-ui';
	import { queryClient } from '#lib/api/queries.js';
	import favicon from '#lib/assets/favicon.svg';
	import LiveRegions from '#lib/components/live-regions.svelte';
	import SkipLink from '#lib/components/skip-link.svelte';
	import { followDisplay } from '#lib/display.svelte.js';
	import { focusHeading } from '#lib/focus.js';
	import { m } from '#lib/paraglide/messages.js';
	import { getLocale, getTextDirection } from '#lib/paraglide/runtime.js';
	import type { LayoutProps } from './$types';

	let { children }: LayoutProps = $props();

	followDisplay();

	$effect(() => {
		document.documentElement.lang = getLocale();
		document.documentElement.dir = getTextDirection();
	});

	// Only a new screen moves focus: a change of its filters or of the place
	// in a book keeps it where the user is.
	afterNavigate(({ from, to, type }) => {
		if (type !== 'enter' && from && to && from.url.pathname !== to.url.pathname) {
			focusHeading(() => document.getElementById('content'));
		}
	});
</script>

<svelte:head>
	<link rel="icon" href={favicon} />
</svelte:head>

<SkipLink target="content" label={m.skip_to_content()} />
<QueryClientProvider client={queryClient}>
	<Tooltip.Provider>
		{@render children()}
	</Tooltip.Provider>
</QueryClientProvider>
<LiveRegions />
