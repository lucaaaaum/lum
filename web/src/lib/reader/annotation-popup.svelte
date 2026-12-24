<script lang="ts" module>
	import type { Anchor } from '#lib/components/popup/popup.svelte';
	import type { Annotation, AnnotationTarget } from '#lib/annotations.js';

	/** What the popup over the book is about: a passage to highlight, an annotation, or those that overlap where the user clicked. */
	export type Focus =
		| {
				kind: 'passage';
				anchor: Anchor;
				target: AnnotationTarget;
				/** Whether it is what the user has selected, rather than the passage of a highlight. */
				selected: boolean;
				writing: boolean;
				/** The user's own highlights of this very passage, the oldest first. */
				same: Annotation[];
				/** The user's own highlights of a part of it, or of more. */
				overlapping: Annotation[];
		  }
		| { kind: 'annotation'; anchor: Anchor; annotation: Annotation }
		| { kind: 'annotations'; anchor: Anchor; annotations: Annotation[] };
</script>

<script lang="ts">
	import SteadyLabel from '#lib/components/steady-label.svelte';
	import { announce, announced } from '#lib/announcer.svelte.js';
	import { Copy, Highlighter, Merge, NotebookPen } from '@lucide/svelte';
	import { createMutation } from '@tanstack/svelte-query';
	import {
		createAnnotation,
		deleteAnnotation,
		maxPassageLength,
		updateAnnotation
	} from '#lib/annotations.js';
	import { describe } from '#lib/api/errors.js';
	import CollectionDot from '#lib/components/collection-dot.svelte';
	import Markdown from '#lib/components/markdown.svelte';
	import Popup from '#lib/components/popup/popup.svelte';
	import { Button } from '#lib/components/ui/button/index.js';
	import { namesOf } from '#lib/documents.js';
	import { m } from '#lib/paraglide/messages.js';
	import CollectionPicker, { type PickedCollection } from './collection-picker.svelte';
	import AnnotationForm from './annotation-form.svelte';

	let {
		documentId,
		focus,
		anchor,
		passage,
		hidden = false,
		userId,
		shareable,
		defaultVisibility,
		instance,
		onwrite,
		onchoose,
		onemphasize,
		onchange,
		onstep,
		onclose,
		groupsInUse = []
	}: {
		documentId: string;
		focus: Focus;
		/** Where the passage is now, when the user moved the ends of the highlight; else where focus says. */
		anchor?: Anchor;
		/** The passage the highlight marks now, once the user moved its ends. */
		passage?: string;
		/** Whether to step aside while the user drags an end of the highlight. */
		hidden?: boolean;
		/** Called to move an end of the user's own highlight by a word; without it, the form does not offer that. */
		onstep?: (edge: 'start' | 'end', direction: 'back' | 'forward') => void;
		/** The signed-in user, who changes only their own annotations. */
		userId: string | undefined;
		shareable: boolean;
		defaultVisibility: Annotation['visibility'];
		instance: string;
		/** Called when the user chooses to write a note on the passage. */
		onwrite: () => void;
		/** Called with the one the user picks among those that overlap, or the highlight of the passage they open. */
		onchoose: (annotation: Annotation) => void;
		/** Called with the annotation pointed at in the list, so its passage stands out, and with null when none is. */
		onemphasize: (annotationId: string | null) => void;
		/** Called with whether the form holds something not saved yet. */
		onchange: (changed: boolean) => void;
		onclose: () => void;
		/** The groups in use in the annotation case, pressed at first in the palette of a new highlight. */
		groupsInUse?: PickedCollection[];
	} = $props();

	const highlight = createMutation(() => ({
		mutationFn: ({
			target,
			collections
		}: {
			target: AnnotationTarget;
			collections: PickedCollection[];
		}) =>
			createAnnotation(documentId, {
				motivation: 'highlighting',
				target,
				collection_ids: collections.length > 0 ? collections.map(({ id }) => id) : undefined
			}),
		onSuccess: onclose
	}));

	// A passage highlighted twice before a highlight could be in several groups
	// keeps the one with a note, which the others may join.
	const same = $derived(focus.kind === 'passage' ? focus.same : []);
	const noted = $derived(same.filter(({ body }) => body));
	const kept = $derived(noted[0] ?? same[0]);
	const twins = $derived(same.filter((each) => each !== kept));
	const mergeable = $derived(noted.length <= 1);

	// The groups shown are those last saved, since the popup stays open while
	// the user presses one after another.
	// svelte-ignore state_referenced_locally
	let groups = $state.raw<PickedCollection[]>(kept?.collections ?? []);

	const regroup = createMutation(() => ({
		mutationFn: (collections: PickedCollection[]) =>
			updateAnnotation(
				documentId,
				kept.id,
				collections.length > 0
					? { collection_ids: collections.map(({ id }) => id) }
					: { clear: ['collections'] }
			),
		onSuccess: (saved) => (groups = saved.collections ?? [])
	}));

	function toggle(collection: PickedCollection) {
		regroup.mutate(
			groups.some(({ id }) => id === collection.id)
				? groups.filter(({ id }) => id !== collection.id)
				: [...groups, collection]
		);
	}

	// The palette of a new highlight: the pans pressed put it in those groups (O2).
	// svelte-ignore state_referenced_locally
	let picked = $state.raw<PickedCollection[]>(groupsInUse);

	function pick(collection: PickedCollection) {
		picked = picked.some(({ id }) => id === collection.id)
			? picked.filter(({ id }) => id !== collection.id)
			: [...picked, collection];
	}

	let copied = $state(false);
	let copyFailure = $state<unknown>();
	async function copy(text: string) {
		try {
			await navigator.clipboard.writeText(text);
			copied = true;
			announce(m.copied());
		} catch (error) {
			copyFailure = error;
		}
	}

	const merge = createMutation(() => ({
		mutationFn: async () => {
			const joined = [...groups];
			for (const collection of twins.flatMap((twin) => twin.collections ?? [])) {
				if (!joined.some(({ id }) => id === collection.id)) {
					joined.push(collection);
				}
			}
			if (joined.length > groups.length) {
				await updateAnnotation(documentId, kept.id, {
					collection_ids: joined.map(({ id }) => id)
				});
			}
			for (const twin of twins) {
				await deleteAnnotation(documentId, twin.id);
			}
		},
		onSuccess: onclose
	}));

	const failure = $derived(highlight.error ?? regroup.error ?? merge.error ?? copyFailure);
</script>

{#snippet row(annotation: Annotation)}
	{@const own = annotation.user.id === userId}
	{@const collections = own ? (annotation.collections ?? []) : []}
	<button
		class="flex w-full items-start gap-2 rounded-md px-1.5 py-1 text-left hover:bg-accent"
		onclick={() => onchoose(annotation)}
		onpointerenter={() => onemphasize(annotation.id)}
		onpointerleave={() => onemphasize(null)}
		onfocus={() => onemphasize(annotation.id)}
		onblur={() => onemphasize(null)}
	>
		<span class="mt-1 flex gap-0.5">
			{#if !own}
				<CollectionDot color="#4a90c2" />
			{:else if collections.length === 0}
				<CollectionDot color="#d9a400" />
			{/if}
			{#each collections as collection (collection.id)}
				<CollectionDot color={collection.color} />
			{/each}
		</span>
		<span class="min-w-0 flex-1">
			<span class="block truncate font-medium">
				{own
					? collections.length > 0
						? namesOf(collections.map(({ name }) => name))
						: m.collection_none()
					: annotation.user.name || annotation.user.username}
			</span>
			<span class="line-clamp-2 font-serif break-words text-muted-foreground">
				{annotation.target.exact}
			</span>
			{#if annotation.body}
				<span class="line-clamp-1 text-xs break-words">{annotation.body}</span>
			{/if}
		</span>
	</button>
{/snippet}

<div
	class={[
		'transition-opacity motion-reduce:transition-none',
		hidden && 'pointer-events-none opacity-0'
	]}
>
	<Popup anchor={anchor ?? focus.anchor} role="dialog" label={m.annotation()}>
		{#if focus.kind === 'annotations'}
			<p class="mb-2 text-xs text-muted-foreground">{m.annotations_here()}</p>
			<ul class="-mx-1.5 grid w-[min(22rem,calc(100vw-3rem))] gap-1">
				{#each focus.annotations as annotation (annotation.id)}
					<li>{@render row(annotation)}</li>
				{/each}
			</ul>
		{:else if focus.kind === 'annotation' && focus.annotation.user.id !== userId}
			<div class="grid gap-1">
				<p class="text-xs text-muted-foreground">
					{focus.annotation.user.name || focus.annotation.user.username}
				</p>
				{#if focus.annotation.body}
					<Markdown source={focus.annotation.body} />
				{:else}
					<p>{m.annotation_highlighted_by_other()}</p>
				{/if}
			</div>
		{:else if focus.kind === 'annotation' || focus.writing}
			<div class="w-[min(22rem,calc(100vw-3rem))]">
				<AnnotationForm
					{documentId}
					annotation={focus.kind === 'annotation' ? focus.annotation : undefined}
					target={focus.kind === 'passage' ? focus.target : undefined}
					{shareable}
					{defaultVisibility}
					{instance}
					{onchange}
					passage={passage ??
						(focus.kind === 'annotation' ? focus.annotation.target.exact : undefined)}
					onstep={focus.kind === 'annotation' && focus.annotation.motivation === 'highlighting'
						? onstep
						: undefined}
					{onclose}
				/>
			</div>
		{:else if kept}
			<div class="grid w-[min(22rem,calc(100vw-3rem))] gap-3">
				<div>
					<p class="mb-2 text-xs text-muted-foreground">{m.annotation_groups_of_highlight()}</p>
					<CollectionPicker
						{documentId}
						chosen={groups}
						disabled={regroup.isPending || merge.isPending}
						{instance}
						onpick={toggle}
					/>
				</div>
				<div class="-mx-1.5 -mb-1.5 flex flex-wrap gap-1 border-t pt-2">
					<Button
						size="sm"
						variant="ghost"
						onclick={() => onchoose({ ...kept, collections: groups })}
					>
						<NotebookPen />{kept.body ? m.annotation_edit_note() : m.annotation_write_note()}
					</Button>
				</div>
				{#if twins.length > 0}
					<div class="border-t pt-3">
						<p class="mb-2 text-xs text-muted-foreground">{m.annotation_twins()}</p>
						{#if mergeable}
							<Button
								size="sm"
								variant="outline"
								disabled={regroup.isPending || merge.isPending}
								onclick={() => merge.mutate()}
							>
								<Merge /><SteadyLabel label={m.annotation_merge()} />
							</Button>
						{:else}
							<ul class="-mx-1.5 grid gap-1">
								{#each twins as twin (twin.id)}
									<li>{@render row(twin)}</li>
								{/each}
							</ul>
						{/if}
					</div>
				{/if}
			</div>
		{:else if (focus.target.exact?.length ?? 0) > maxPassageLength}
			<p>{m.annotation_passage_too_long()}</p>
		{:else}
			{@const target = focus.target}
			<div
				data-slot="palette"
				class="-m-1.5 grid w-[min(23rem,calc(100vw-2rem))] gap-3 rounded-md p-1.5"
			>
				<div>
					<p class="mb-2 text-xs text-muted-foreground">{m.collections_of_highlight_new()}</p>
					<CollectionPicker
						{documentId}
						chosen={picked}
						disabled={highlight.isPending}
						{instance}
						onpick={pick}
					/>
				</div>
				<div class="flex flex-wrap gap-1 border-t pt-2">
					<Button
						size="sm"
						disabled={highlight.isPending}
						onclick={() => highlight.mutate({ target, collections: picked })}
					>
						<Highlighter /><SteadyLabel label={m.annotation_highlight()} />
					</Button>
					<Button size="sm" variant="ghost" disabled={highlight.isPending} onclick={onwrite}>
						<NotebookPen /><SteadyLabel label={m.annotation_write_note()} />
					</Button>
					<Button size="sm" variant="ghost" onclick={() => copy(target.exact ?? '')}>
						<Copy /><SteadyLabel label={copied ? m.copied() : m.copy()} />
					</Button>
				</div>
			</div>
			{#if focus.overlapping.length > 0}
				<div class="mt-3 w-[min(22rem,calc(100vw-3rem))] border-t pt-3">
					<p class="mb-2 text-xs text-muted-foreground">{m.annotations_overlapping()}</p>
					<ul class="-mx-1.5 grid gap-1">
						{#each focus.overlapping as annotation (annotation.id)}
							<li>{@render row(annotation)}</li>
						{/each}
					</ul>
				</div>
			{/if}
		{/if}
		{#if failure}
			<p class="mt-2 text-destructive" {@attach announced('assertive')}>
				{describe(failure, instance)}
			</p>
		{/if}
	</Popup>
</div>
