<script lang="ts">
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { session } from '#lib/session.svelte.js';
	import type { LayoutProps } from './$types';

	let { children }: LayoutProps = $props();

	$effect(() => {
		if (session.token) {
			goto(resolve('/(app)'), { replaceState: true });
		}
	});
</script>

<main class="flex min-h-svh items-center justify-center p-6">
	<div class="w-full max-w-sm">
		{@render children()}
	</div>
</main>
