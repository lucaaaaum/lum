<script lang="ts">
	import { createMutation } from '@tanstack/svelte-query';
	import { Monitor, Moon, Sun } from '@lucide/svelte';
	import { api, bodyOf } from '#lib/api/client.js';
	import { mySettingsQuery, queryClient } from '#lib/api/queries.js';
	import ChoiceField from '#lib/components/choice-field.svelte';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as Popover from '#lib/components/ui/popover/index.js';
	import { type ColorScheme, display, showColorScheme } from '#lib/display.svelte.js';
	import { m } from '#lib/paraglide/messages.js';

	const names = $derived({
		system: m.color_scheme_system(),
		light: m.color_scheme_light(),
		dark: m.color_scheme_dark()
	});
	const icons = { system: Monitor, light: Sun, dark: Moon };
	const Icon = $derived(icons[display.colorScheme]);

	// The choice shows at once and is saved behind it, so the next change
	// never waits for the last.
	const save = createMutation(() => ({
		mutationFn: (scheme: ColorScheme) =>
			bodyOf(api.PATCH('/users/me/settings', { body: { color_scheme: scheme } })),
		onSuccess: (saved) => queryClient.setQueryData(mySettingsQuery().queryKey, saved)
	}));

	function choose(scheme: ColorScheme) {
		showColorScheme(scheme);
		save.mutate(scheme);
	}
</script>

<Popover.Root>
	<Popover.Trigger>
		{#snippet child({ props })}
			<Button
				{...props}
				variant="ghost"
				size="icon-sm"
				aria-label={m.color_scheme_now({ scheme: names[display.colorScheme] })}
			>
				<Icon aria-hidden="true" />
			</Button>
		{/snippet}
	</Popover.Trigger>
	<Popover.Content align="end" class="w-64">
		<ChoiceField
			bind:value={() => display.colorScheme, choose}
			name="bar-color-scheme"
			legend={m.color_scheme()}
			options={[
				{ value: 'system', label: names.system, hint: m.color_scheme_system_hint() },
				{ value: 'light', label: names.light },
				{ value: 'dark', label: names.dark }
			]}
		/>
	</Popover.Content>
</Popover.Root>
