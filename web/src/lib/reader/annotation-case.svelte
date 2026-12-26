<script lang="ts" module>
	/** What the reader holds: nothing, or a tool taken from the case. */
	export type Tool = 'none' | 'highlighter' | 'eraser' | 'note-pad';
</script>

<script lang="ts">
	import { Eraser, Highlighter, NotebookPen, X } from '@lucide/svelte';
	import { tick } from 'svelte';
	import { announce } from '#lib/announcer.svelte.js';
	import ShortcutTooltip from '#lib/components/shortcut-tooltip.svelte';
	import { m } from '#lib/paraglide/messages.js';
	import { ariaKeys, shortcut } from '#lib/shortcuts.svelte.js';
	import CollectionPicker, { type PickedCollection } from './collection-picker.svelte';

	/**
	 * The annotation case, a shallow tin held in the reader's bar, the same in
	 * every theme, which chooses only its material (DESIGN.md R113–R118): the
	 * tools lie in it in a fixed order, the groups' pans beside them, and the
	 * inside of the lid says what is in hand. A tool taken rises out of its
	 * place and marks the text straight away; Escape puts it back. Shut, the
	 * case shows only what is in hand.
	 */
	let {
		documentId,
		instance,
		tool = $bindable('none'),
		groups = $bindable([])
	}: {
		documentId: string;
		instance: string;
		tool?: Tool;
		groups?: PickedCollection[];
	} = $props();

	const tools = [
		{ id: 'highlighter', icon: Highlighter, name: () => m.tool_highlighter() },
		{ id: 'eraser', icon: Eraser, name: () => m.tool_eraser() },
		{ id: 'note-pad', icon: NotebookPen, name: () => m.tool_note_pad() }
	] as const;

	const inHand = $derived(tools.find(({ id }) => id === tool));
	const lid = $derived(
		[inHand?.name() ?? m.case_empty_hand(), ...groups.map(({ name }) => name)].join(' · ')
	);

	let open = $state(false);
	let panel: HTMLElement | undefined = $state();
	let latch: HTMLElement | undefined = $state();
	const id = $props.id();

	export async function show() {
		open = true;
		await tick();
		panel?.querySelector<HTMLElement>('input:checked, input')?.focus();
	}

	function shut(back = false) {
		open = false;
		if (back) {
			latch?.focus();
		}
	}

	function take(chosen: Tool) {
		tool = tool === chosen ? 'none' : chosen;
		const named = tools.find(({ id }) => id === (tool === 'none' ? chosen : tool))?.name() ?? '';
		announce(tool === 'none' ? m.tool_put_back({ tool: named }) : m.tool_taken({ tool: named }));
	}

	/** Puts the tool in hand back in the case; true when there was one. */
	export function putBack(): boolean {
		if (tool === 'none') {
			return false;
		}
		take(tool);
		return true;
	}

	function pick(collection: PickedCollection) {
		groups = groups.some(({ id }) => id === collection.id)
			? groups.filter(({ id }) => id !== collection.id)
			: [...groups, collection];
	}

	$effect(() => shortcut('case', () => (open ? shut(true) : show())));

	function pressed(event: KeyboardEvent) {
		if (event.key === 'Escape') {
			event.preventDefault();
			event.stopPropagation();
			shut(true);
		}
	}

	function left(event: FocusEvent) {
		const next = event.relatedTarget as Node | null;
		if (open && next && !panel?.parentElement?.contains(next)) {
			shut();
		}
	}
</script>

<!-- A click in the book's frame reaches this window only as its blur. -->
<svelte:window
	onblur={() => open && shut()}
	onpointerdown={(event) => {
		if (open && !panel?.parentElement?.contains(event.target as Node)) {
			shut();
		}
	}}
/>

<div class="relative max-w-[min(20rem,40vw)] min-w-[44px]" onfocusout={left}>
	<ShortcutTooltip action="case" label={m.case()}>
		{#snippet trigger(hint)}
			<button
				{...hint}
				bind:this={latch}
				data-slot="case"
				data-holding={tool === 'none' ? undefined : tool}
				class="flex h-9 w-full items-center gap-2 rounded-md px-2 text-sm"
				aria-expanded={open}
				aria-controls="{id}-case"
				aria-label="{m.case()}: {lid}"
				aria-keyshortcuts={ariaKeys('case')}
				onclick={() => (open ? shut() : show())}
			>
				<span
					data-slot="case-tool"
					data-out={tool === 'none' ? undefined : true}
					aria-hidden="true"
				>
					{#if inHand}<inHand.icon class="size-4" />{:else}<Highlighter
							class="size-4 opacity-40"
						/>{/if}
				</span>
				<span class={['truncate', tool === 'none' && groups.length === 0 && 'max-sm:hidden']}>
					{lid}
				</span>
			</button>
		{/snippet}
	</ShortcutTooltip>
	{#if tool !== 'none'}
		<button
			data-slot="case-put-back"
			class="absolute -top-1.5 -right-1.5 grid size-5 place-items-center rounded-full border bg-background"
			aria-label={m.case_put_back()}
			onclick={() => putBack()}
		>
			<X class="size-3" aria-hidden="true" />
		</button>
	{/if}
	{#if open}
		<!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
		<div
			bind:this={panel}
			id="{id}-case"
			role="toolbar"
			tabindex="-1"
			aria-label={m.case()}
			data-slot="case-panel"
			class="absolute bottom-full left-0 z-30 mb-2 grid w-[min(30rem,calc(100vw-2rem))] gap-3 rounded-lg p-3 text-sm shadow-lg max-sm:fixed max-sm:inset-x-2 max-sm:bottom-(--footer-height) max-sm:w-auto"
			onkeydown={pressed}
		>
			<p data-slot="case-lid" class="truncate rounded-md px-3 py-1.5 text-center">{lid}</p>
			<div class="grid gap-3 sm:grid-cols-[auto_1fr]">
				<fieldset class="grid content-start gap-1.5">
					<legend class="mb-1 text-xs text-muted-foreground">{m.case_tools()}</legend>
					{#each tools as each (each.id)}
						<label
							data-slot="case-cavity"
							data-empty={tool === each.id || undefined}
							class="flex cursor-pointer items-center gap-2 rounded-md px-2 py-1.5"
						>
							<input
								type="radio"
								name="{id}-tool"
								class="sr-only"
								value={each.id}
								checked={tool === each.id}
								onclick={() => take(each.id)}
								onkeydown={(event) => {
									if (event.key === ' ' || event.key === 'Enter') {
										event.preventDefault();
										take(each.id);
									}
								}}
							/>
							<span
								data-slot="case-tool"
								data-out={tool === each.id || undefined}
								aria-hidden="true"
							>
								<each.icon class="size-4" />
							</span>
							<span class={[tool === each.id && 'font-semibold']}>{each.name()}</span>
						</label>
					{/each}
				</fieldset>
				<div>
					<p class="mb-1 text-xs text-muted-foreground">{m.case_groups()}</p>
					<CollectionPicker {documentId} chosen={groups} {instance} onpick={pick} />
				</div>
			</div>
		</div>
	{/if}
</div>
