<script lang="ts" module>
	import type { Anchor } from '#lib/components/popup/popup.svelte';
	import type { Annotation, AnnotationTarget } from '#lib/annotations.js';

	/** What the popup over the book is about: a passage just selected, or an annotation. */
	export type Focus =
		| { kind: 'passage'; anchor: Anchor; target: AnnotationTarget; writing: boolean }
		| { kind: 'annotation'; anchor: Anchor; annotation: Annotation };
</script>

<script lang="ts">
	import { Highlighter, NotebookPen } from '@lucide/svelte';
	import { createMutation } from '@tanstack/svelte-query';
	import { createAnnotation, maxPassageLength } from '#lib/annotations.js';
	import { describe } from '#lib/api/errors.js';
	import Markdown from '#lib/components/markdown.svelte';
	import Popup from '#lib/components/popup/popup.svelte';
	import { Button } from '#lib/components/ui/button/index.js';
	import { m } from '#lib/paraglide/messages.js';
	import CollectionPicker from './collection-picker.svelte';
	import AnnotationForm from './annotation-form.svelte';

	let {
		documentId,
		focus,
		userId,
		shareable,
		defaultVisibility,
		instance,
		onwrite,
		onclose
	}: {
		documentId: string;
		focus: Focus;
		/** The signed-in user, who changes only their own annotations. */
		userId: string | undefined;
		shareable: boolean;
		defaultVisibility: Annotation['visibility'];
		instance: string;
		/** Called when the user chooses to write a note on the passage. */
		onwrite: () => void;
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

<Popup anchor={focus.anchor} role="dialog" label={m.annotation()}>
	{#if focus.kind === 'annotation' && focus.annotation.user.id !== userId}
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
