<script lang="ts">
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import DeviceLanguage from '#lib/components/device-language.svelte';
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
	<div class="grid w-full max-w-sm gap-4">
		{@render children()}
		<DeviceLanguage />
	</div>
</main>
