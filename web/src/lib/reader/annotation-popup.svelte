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
		  }
		| { kind: 'annotation'; anchor: Anchor; annotation: Annotation }
		| { kind: 'annotations'; anchor: Anchor; annotations: Annotation[] };
</script>

<script lang="ts">
	import { Highlighter, NotebookPen } from '@lucide/svelte';
	import { createMutation } from '@tanstack/svelte-query';
	import { createAnnotation, maxPassageLength } from '#lib/annotations.js';
	import { describe } from '#lib/api/errors.js';
	import CollectionDot from '#lib/components/collection-dot.svelte';
	import Markdown from '#lib/components/markdown.svelte';
	import Popup from '#lib/components/popup/popup.svelte';
	import { Button } from '#lib/components/ui/button/index.js';
	import { m } from '#lib/paraglide/messages.js';
	import CollectionPicker from './collection-picker.svelte';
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
		onagain,
		onemphasize,
		onchange,
		onstep,
		onclose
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
		/** Called with the one the user picks among those that overlap. */
		onchoose: (annotation: Annotation) => void;
		/** Called to highlight the passage of an annotation once more. */
		onagain: (annotation: Annotation) => void;
		/** Called with the annotation pointed at in the list, so its passage stands out, and with null when none is. */
		onemphasize: (annotationId: string | null) => void;
		/** Called with whether the form holds something not saved yet. */
		onchange: (changed: boolean) => void;
		onclose: () => void;
	} = $props();

	const highlight = createMutation(() => ({
		mutationFn: ({ target, collectionId }: { target: AnnotationTarget; collectionId?: string }) =>
			createAnnotation(documentId, {
				motivation: 'highlighting',
				target,
				collection_id: collectionId
			}),
		onSuccess: onclose
	}));
</script>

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
					{@const own = annotation.user.id === userId}
					<li>
						<button
							class="flex w-full items-start gap-2 rounded-md px-1.5 py-1 text-left hover:bg-accent"
							onclick={() => onchoose(annotation)}
							onpointerenter={() => onemphasize(annotation.id)}
							onpointerleave={() => onemphasize(null)}
							onfocus={() => onemphasize(annotation.id)}
							onblur={() => onemphasize(null)}
						>
							<span class="mt-1 flex">
								<CollectionDot
									color={own ? (annotation.collection?.color ?? '#d9a400') : '#4a90c2'}
								/>
							</span>
							<span class="min-w-0 flex-1">
								<span class="block truncate font-medium">
									{own
										? (annotation.collection?.name ?? m.collection_none())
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
					</li>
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
					{onagain}
					{onchange}
					passage={passage ??
						(focus.kind === 'annotation' ? focus.annotation.target.exact : undefined)}
					onstep={focus.kind === 'annotation' && focus.annotation.motivation === 'highlighting'
						? onstep
						: undefined}
					{onclose}
				/>
			</div>
		{:else if (focus.target.exact?.length ?? 0) > maxPassageLength}
			<p>{m.annotation_passage_too_long()}</p>
		{:else}
			{@const target = focus.target}
			<div class="-m-1.5 flex flex-wrap gap-1">
				<Button
					size="sm"
					variant="ghost"
					disabled={highlight.isPending}
					onclick={() => highlight.mutate({ target })}
				>
					<Highlighter />{m.annotation_highlight()}
				</Button>
				<Button size="sm" variant="ghost" disabled={highlight.isPending} onclick={onwrite}>
					<NotebookPen />{m.annotation_write_note()}
				</Button>
			</div>
			<div class="mt-3 w-[min(22rem,calc(100vw-3rem))] border-t pt-3">
				<p class="mb-2 text-xs text-muted-foreground">{m.collection_highlight_in()}</p>
				<CollectionPicker
					{documentId}
					disabled={highlight.isPending}
					{instance}
					onpick={({ id }) => highlight.mutate({ target, collectionId: id })}
				/>
			</div>
			{#if highlight.error}
				<p class="mt-2 text-destructive" role="alert">{describe(highlight.error, instance)}</p>
			{/if}
		{/if}
	</Popup>
</div>
