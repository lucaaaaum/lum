<!-- @component The way to save a long form, which stays on screen however far the user scrolls. -->
<script lang="ts">
	import SteadyLabel from '#lib/components/steady-label.svelte';
	import { announced } from '#lib/announcer.svelte.js';
	import ShortcutTooltip from '#lib/components/shortcut-tooltip.svelte';
	import * as Alert from '#lib/components/ui/alert/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { m } from '#lib/paraglide/messages.js';
	import { ariaKeys, shortcut } from '#lib/shortcuts.svelte.js';

	let {
		form,
		changed,
		pending,
		saved,
		error,
		ondiscard
	}: {
		/** The id of the form it saves. */
		form: string;
		changed: boolean;
		pending: boolean;
		saved: boolean;
		error?: string;
		ondiscard: () => void;
	} = $props();

	// Submitting through the form keeps the browser's checks of its fields.
	$effect(() =>
		shortcut('save', () => {
			if (changed && !pending) {
				(document.getElementById(form) as HTMLFormElement | null)?.requestSubmit();
			}
		})
	);
</script>

<div
	data-slot="save-bar"
	class={[
		'sticky bottom-(--bottom-bar) z-10 grid gap-3 rounded-t-lg border bg-card p-3 text-card-foreground',
		// On a phone, where the navigation is a bar of its own, it takes room only when it has something to say.
		!changed && !pending && !saved && !error && 'max-sm:hidden'
	]}
>
	{#if error}
		<Alert.Root variant="destructive">
			<Alert.Description class="whitespace-pre-line">{error}</Alert.Description>
		</Alert.Root>
	{/if}
	<div class="flex flex-wrap items-center justify-end gap-3">
		<p class="me-auto ps-1 text-sm text-muted-foreground">
			{#if changed}
				{m.changes_unsaved()}
			{:else if saved}
				<span {@attach announced()}>{m.saved()}</span>
			{:else}
				{m.changes_none()}
			{/if}
		</p>
		{#if changed}
			<Button variant="ghost" onclick={ondiscard} disabled={pending}>
				<SteadyLabel label={m.discard_changes()} />
			</Button>
		{/if}
		<ShortcutTooltip action="save" label={m.save()}>
			{#snippet trigger(hint)}
				<Button
					{...hint}
					type="submit"
					{form}
					disabled={!changed || pending}
					aria-keyshortcuts={ariaKeys('save')}
				>
					<SteadyLabel label={m.save()} />
				</Button>
			{/snippet}
		</ShortcutTooltip>
	</div>
</div>
