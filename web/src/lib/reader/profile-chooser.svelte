<script lang="ts">
	import type { components } from '#lib/api/schema.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { m } from '#lib/paraglide/messages.js';
	import ProfileForm from './profile-form.svelte';

	type Profile = components['schemas']['ProfileDto'];

	let {
		profiles,
		current,
		onchosen,
		oncancel
	}: {
		profiles: Profile[];
		/** The profile the device reads with, when it has one. */
		current?: string;
		onchosen: (profile: Profile) => void;
		/** Closes the choice, offered only when the device already has a profile. */
		oncancel?: () => void;
	} = $props();

	// A user without profiles has nothing to choose from, so the choice starts
	// at creating the first one.
	let creating = $state(false);
	const firstProfile = $derived(profiles.length === 0);
</script>

<div class="mx-auto grid w-full max-w-lg gap-6 p-4 sm:p-6">
	{#if firstProfile || creating}
		<div class="grid gap-1">
			<h2 class="text-xl font-semibold">
				{firstProfile ? m.reader_first_profile() : m.reader_new_profile()}
			</h2>
			<p class="text-sm text-muted-foreground">{m.reader_first_profile_hint()}</p>
		</div>
		<ProfileForm onsaved={onchosen} oncancel={firstProfile ? oncancel : () => (creating = false)} />
	{:else}
		<div class="grid gap-1">
			<h2 class="text-xl font-semibold">{m.reader_choose_profile()}</h2>
			<p class="text-sm text-muted-foreground">{m.reader_choose_profile_hint()}</p>
		</div>
		<ul class="grid gap-2">
			{#each profiles as profile (profile.id)}
				<li>
					<button
						class={[
							'grid w-full gap-0.5 rounded-lg border px-4 py-3 text-left hover:bg-accent',
							profile.id === current && 'border-primary'
						]}
						aria-current={profile.id === current ? 'true' : undefined}
						onclick={() => onchosen(profile)}
					>
						<span class="font-medium">{profile.name}</span>
						<span class="text-sm text-muted-foreground">
							{profile.flow.value === 'paged' ? m.reader_paged() : m.reader_scrolled()}
						</span>
					</button>
				</li>
			{/each}
		</ul>
		<div class="flex flex-wrap gap-3">
			<Button variant="outline" onclick={() => (creating = true)}>{m.reader_new_profile()}</Button>
			{#if oncancel}
				<Button variant="ghost" onclick={oncancel}>{m.cancel()}</Button>
			{/if}
		</div>
	{/if}
</div>
