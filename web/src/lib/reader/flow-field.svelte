<script lang="ts">
	import { RadioGroup } from 'bits-ui';
	import { m } from '#lib/paraglide/messages.js';

	type Flow = 'paged' | 'scrolled';

	let { value = $bindable(), name }: { value: Flow; name: string } = $props();

	const options = $derived([
		{ value: 'paged' as const, label: m.reader_paged(), hint: m.reader_paged_hint() },
		{ value: 'scrolled' as const, label: m.reader_scrolled(), hint: m.reader_scrolled_hint() }
	]);

	const lines = [14, 20, 26, 32, 38, 44];
</script>

<fieldset class="grid gap-3">
	<legend class="mb-3 text-sm font-medium">{m.reader_flow()}</legend>
	<RadioGroup.Root
		bind:value={() => value, (chosen) => (value = chosen as Flow)}
		{name}
		class="grid grid-cols-2 gap-3"
	>
		{#each options as option (option.value)}
			<RadioGroup.Item
				value={option.value}
				class="grid gap-2 rounded-lg border p-3 text-left outline-none hover:bg-accent focus-visible:ring-3 focus-visible:ring-ring/50 data-[state=checked]:border-primary data-[state=checked]:ring-1 data-[state=checked]:ring-primary"
				aria-label={option.label}
				aria-describedby="{name}-{option.value}-hint"
			>
				<svg
					viewBox="0 0 80 56"
					class="h-16 w-full text-muted-foreground"
					fill="none"
					stroke="currentColor"
					stroke-linecap="round"
					aria-hidden="true"
				>
					{#if option.value === 'paged'}
						<rect x="22" y="4" width="36" height="48" rx="2" class="fill-background" />
						{#each lines as y (y)}
							<line x1="27" x2={y === 44 ? 43 : 53} y1={y} y2={y} stroke-opacity="0.6" />
						{/each}
						<path d="M12 22 l-6 6 6 6 M68 22 l6 6 -6 6" stroke-width="2" />
					{:else}
						<path d="M22 56 V6 a2 2 0 0 1 2 -2 h32 a2 2 0 0 1 2 2 V56" class="fill-background" />
						{#each [...lines, 50, 56] as y (y)}
							<line x1="27" x2="53" y1={y} y2={y} stroke-opacity="0.6" />
						{/each}
						<line x1="64" x2="64" y1="4" y2="52" stroke-opacity="0.3" stroke-width="2" />
						<line x1="64" x2="64" y1="10" y2="24" stroke-width="2" />
					{/if}
				</svg>
				<span class="font-medium">{option.label}</span>
				<span id="{name}-{option.value}-hint" class="text-sm text-muted-foreground">
					{option.hint}
				</span>
			</RadioGroup.Item>
		{/each}
	</RadioGroup.Root>
</fieldset>
