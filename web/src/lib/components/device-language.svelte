<script lang="ts">
	import { Languages } from '@lucide/svelte';
	import {
		browserLocale,
		chooseDeviceLanguage,
		deviceChoice,
		localeOf,
		nameOf
	} from '#lib/language.js';
	import { m } from '#lib/paraglide/messages.js';
	import { baseLocale, locales } from '#lib/paraglide/runtime.js';

	const chosen = deviceChoice() ?? '';
</script>

<div class="flex items-center justify-center gap-2 text-sm text-muted-foreground">
	<Languages class="size-4 shrink-0" aria-hidden="true" />
	<label for="device-language" class="sr-only">{m.interface_language()}</label>
	<select
		id="device-language"
		class="h-8 min-w-0 rounded-md border border-input bg-transparent px-2 text-sm text-foreground shadow-xs outline-none focus-visible:border-ring focus-visible:ring-3 focus-visible:ring-ring/50 dark:bg-input/30"
		value={chosen}
		onchange={(event) => chooseDeviceLanguage(localeOf(event.currentTarget.value))}
	>
		<option value="">
			{m.interface_language_browser({ language: nameOf(browserLocale() ?? baseLocale) })}
		</option>
		{#each locales as locale (locale)}
			<option value={locale} lang={locale}>{nameOf(locale)}</option>
		{/each}
	</select>
</div>
