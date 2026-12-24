<!-- @component One choice among a few, in the space of a line: the list explains every option, and the explanation of the chosen one stays under the field once the list closes. -->
<script lang="ts" generics="T extends string">
	import SteadyText from '#lib/components/steady-text.svelte';
	import SavedMark from '#lib/components/saved-mark.svelte';
	import { Label } from '#lib/components/ui/label/index.js';
	import * as Select from '#lib/components/ui/select/index.js';

	let {
		value = $bindable(),
		id,
		label,
		description,
		options,
		saved = false,
		disabled = false
	}: {
		value: T;
		id: string;
		label: string;
		description?: string;
		options: { value: T; label: string; hint?: string; lang?: string }[];
		/** Whether it was just saved on its own, outside a form. */
		saved?: boolean;
		disabled?: boolean;
	} = $props();

	const chosen = $derived(options.find((option) => option.value === value));
	const hints = $derived(options.flatMap((option) => option.hint ?? []));
	const describedBy = $derived(
		[description && `${id}-description`, chosen?.hint && `${id}-hint`].filter(Boolean).join(' ')
	);

	// The list takes an empty value for no choice at all, while here it may
	// name an option, such as the device's language, so options go by position.
	const position = $derived(String(options.findIndex((option) => option.value === value)));
	const items = $derived(
		options.map((option, index) => ({ value: String(index), label: option.label }))
	);
</script>

<div class="grid max-w-md min-w-0 content-start gap-2">
	<div class="grid gap-1">
		<div class="flex flex-wrap items-center gap-x-3 gap-y-1">
			<Label for={id}><SteadyText text={label} /></Label>
			{#if saved}<SavedMark />{/if}
		</div>
		{#if description}
			<p id="{id}-description" class="text-sm text-muted-foreground">
				<SteadyText text={description} />
			</p>
		{/if}
	</div>
	<Select.Root
		type="single"
		{items}
		{disabled}
		bind:value={() => position, (index) => (value = options[Number(index)].value)}
	>
		<Select.Trigger
			{id}
			class="w-full"
			lang={chosen?.lang}
			aria-describedby={describedBy || undefined}
		>
			<span class="truncate">{chosen?.label}</span>
		</Select.Trigger>
		<Select.Content
			align="end"
			class="w-[min(24rem,calc(100vw-2rem))] min-w-(--bits-select-anchor-width) p-1"
		>
			{#each options as option, index (option.value)}
				<Select.Item value={String(index)} label={option.label}>
					<span class="grid gap-0.5 whitespace-normal">
						<span class="font-medium" lang={option.lang}>
							{option.label}
						</span>
						{#if option.hint}
							<span class="text-muted-foreground">{option.hint}</span>
						{/if}
					</span>
				</Select.Item>
			{/each}
		</Select.Content>
	</Select.Root>
	{#if hints.length > 0}
		<p id="{id}-hint" class="text-sm text-muted-foreground">
			<SteadyText text={chosen?.hint} among={hints} />
		</p>
	{/if}
</div>
