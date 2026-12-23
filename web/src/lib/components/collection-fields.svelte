<script lang="ts">
	import { Check } from '@lucide/svelte';
	import { collectionColors } from '#lib/annotation-collections.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import { m } from '#lib/paraglide/messages.js';
	import FieldError from '#lib/components/field-error.svelte';
	import { describedBy } from '#lib/field-errors.js';

	let {
		name = $bindable(),
		color = $bindable(),
		nameError
	}: { name: string; color: string; nameError?: string } = $props();

	const id = $props.id();
	const custom = $derived(!collectionColors.some(({ value }) => value === color));
</script>

<div class="grid gap-1.5">
	<Label for="{id}-name">{m.collection_name()}</Label>
	<Input
		id="{id}-name"
		bind:value={name}
		maxlength={100}
		placeholder={m.collection_name_example()}
		required
		aria-invalid={nameError ? true : undefined}
		aria-describedby={describedBy(nameError && `${id}-name-error`)}
	/>
	<FieldError id="{id}-name-error" message={nameError} />
</div>
<fieldset>
	<legend class="mb-1.5 text-sm font-medium">{m.collection_color()}</legend>
	<div class="flex flex-wrap items-center gap-1.5">
		{#each collectionColors as { value, label } (value)}
			<button
				type="button"
				class="grid size-7 place-items-center rounded-full border border-black/15 outline-offset-2 aria-pressed:outline-2 aria-pressed:outline-ring"
				style:background-color={value}
				aria-label={label()}
				aria-pressed={value === color}
				onclick={() => (color = value)}
			>
				{#if value === color}
					<Check class="size-4 text-white drop-shadow-[0_0_1px_black]" aria-hidden="true" />
				{/if}
			</button>
		{/each}
		<label
			class={[
				'flex h-7 cursor-pointer items-center gap-1.5 rounded-full border px-2 text-xs outline-offset-2 focus-within:ring-2 focus-within:ring-ring',
				custom && 'outline-2 outline-ring'
			]}
		>
			<input
				type="color"
				class="size-4 cursor-pointer appearance-none rounded-full border-0 bg-transparent p-0 [&::-moz-color-swatch]:rounded-full [&::-moz-color-swatch]:border-0 [&::-webkit-color-swatch]:rounded-full [&::-webkit-color-swatch]:border-0 [&::-webkit-color-swatch-wrapper]:p-0"
				bind:value={color}
			/>
			{m.collection_other_color()}
		</label>
	</div>
</fieldset>
