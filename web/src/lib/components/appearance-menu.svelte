<!-- @component The theme and light or dark, one press away on every screen. -->
<script lang="ts">
	import { createMutation } from '@tanstack/svelte-query';
	import { Monitor, Moon, Sun } from '@lucide/svelte';
	import { api, bodyOf } from '#lib/api/client.js';
	import { mySettingsQuery, queryClient } from '#lib/api/queries.js';
	import type { components } from '#lib/api/schema.js';
	import ThemeChoice from '#lib/components/theme-choice.svelte';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as Popover from '#lib/components/ui/popover/index.js';
	import {
		type ColorScheme,
		type Theme,
		display,
		showColorScheme,
		showTheme
	} from '#lib/display.svelte.js';
	import { m } from '#lib/paraglide/messages.js';

	const schemes: { value: ColorScheme; label: string; icon: typeof Sun }[] = $derived([
		{ value: 'system', label: m.color_scheme_device(), icon: Monitor },
		{ value: 'light', label: m.color_scheme_light(), icon: Sun },
		{ value: 'dark', label: m.color_scheme_dark(), icon: Moon }
	]);
	const Icon = $derived(
		schemes.find(({ value }) => value === display.colorScheme)?.icon ?? Monitor
	);

	type Changes = Partial<Pick<components['schemas']['SettingsDto'], 'theme' | 'color_scheme'>>;

	// A choice shows at once and is saved behind it, so the next one never
	// waits for the last. Saving in turn keeps an earlier answer from undoing
	// what was chosen after it.
	const save = createMutation(() => ({
		scope: { id: 'appearance' },
		mutationFn: (changes: Changes) => bodyOf(api.PATCH('/users/me/settings', { body: changes })),
		onSuccess: (saved) => {
			if (queryClient.isMutating({ mutationKey: ['appearance'] }) <= 1) {
				queryClient.setQueryData(mySettingsQuery().queryKey, saved);
			}
		},
		mutationKey: ['appearance']
	}));

	function chooseScheme(scheme: ColorScheme) {
		showColorScheme(scheme);
		save.mutate({ color_scheme: scheme });
	}

	function chooseTheme(theme: Theme) {
		showTheme(theme);
		save.mutate({ theme });
	}
</script>

<Popover.Root>
	<Popover.Trigger>
		{#snippet child({ props })}
			<Button {...props} variant="ghost" size="icon-sm" aria-label={m.appearance()}>
				<Icon aria-hidden="true" />
			</Button>
		{/snippet}
	</Popover.Trigger>
	<Popover.Content
		align="end"
		class="max-h-(--bits-popover-content-available-height) w-80 max-w-[calc(100vw-1rem)] gap-4 overflow-y-auto"
		aria-label={m.appearance()}
	>
		<div role="group" aria-label={m.color_scheme()} class="grid grid-cols-3 gap-2">
			{#each schemes as scheme (scheme.value)}
				<button
					type="button"
					class="flex items-center justify-center gap-1.5 rounded-md border px-2 py-1.5 text-sm hover:bg-accent aria-pressed:border-foreground aria-pressed:font-medium aria-pressed:ring-1 aria-pressed:ring-foreground"
					aria-pressed={display.colorScheme === scheme.value}
					onclick={() => chooseScheme(scheme.value)}
				>
					<scheme.icon class="size-4 shrink-0" aria-hidden="true" />{scheme.label}
				</button>
			{/each}
		</div>
		<ThemeChoice value={display.theme} onchoose={chooseTheme} />
	</Popover.Content>
</Popover.Root>
