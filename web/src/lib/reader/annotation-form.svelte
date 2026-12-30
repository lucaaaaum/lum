<script lang="ts">
	import { announced } from '#lib/announcer.svelte.js';
	import { ChevronLeft, ChevronRight, Trash2, UnfoldHorizontal } from '@lucide/svelte';
	import { createMutation } from '@tanstack/svelte-query';
	import { onMount } from 'svelte';
	import {
		type Annotation,
		type AnnotationChanges,
		type AnnotationTarget,
		createAnnotation,
		deleteAnnotation,
		maxNoteLength,
		updateAnnotation
	} from '#lib/annotations.js';
	import { describe } from '#lib/api/errors.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import { Switch } from '#lib/components/ui/switch/index.js';
	import { Textarea } from '#lib/components/ui/textarea/index.js';
	import { m } from '#lib/paraglide/messages.js';

	import CollectionPicker, { type PickedCollection } from './collection-picker.svelte';

	let {
		documentId,
		annotation,
		target,
		shareable,
		defaultVisibility,
		instance,
		onchange,
		passage,
		onstep,
		onclose
	}: {
		documentId: string;
		/** The annotation to change; a new highlight of target is made without it. */
		annotation?: Annotation;
		target?: AnnotationTarget;
		/** Whether the instance lets users show their annotations to others. */
		shareable: boolean;
		defaultVisibility: Annotation['visibility'];
		instance: string;
		/** Called with whether the form holds something not saved yet. */
		onchange?: (changed: boolean) => void;
		/** The passage the highlight marks, as it stands. */
		passage?: string;
		/** Called to move an end of the highlight by a word, which is saved at once; without it, the form does not offer that. */
		onstep?: (edge: 'start' | 'end', direction: 'back' | 'forward') => void;
		/** Called once the annotation was saved or deleted, or the user gave up. */
		onclose: () => void;
	} = $props();

	const id = $props.id();
	const bookmark = $derived(annotation?.motivation === 'bookmarking');

	// The form is for one annotation as it was when it opened.
	// svelte-ignore state_referenced_locally
	let body = $state(annotation?.body ?? '');
	// svelte-ignore state_referenced_locally
	let visibility = $state(annotation?.visibility ?? (shareable ? defaultVisibility : 'private'));
	// svelte-ignore state_referenced_locally
	let collections = $state.raw<PickedCollection[]>(annotation?.collections ?? []);
	let confirming = $state(false);
	let adjusting = $state(false);
	let form: HTMLFormElement | undefined = $state();

	onMount(() => form?.querySelector<HTMLElement>('textarea, input')?.focus());

	// svelte-ignore state_referenced_locally
	const initialVisibility = visibility;
	const changed = $derived(
		body !== (annotation?.body ?? '') ||
			visibility !== initialVisibility ||
			!sameIds(collections, annotation?.collections ?? [])
	);
	$effect(() => onchange?.(changed));

	const save = createMutation(() => ({
		mutationFn: async () => {
			if (annotation) {
				await updateAnnotation(documentId, annotation.id, {
					...(body === (annotation.body ?? '') ? {} : { body }),
					...(visibility === annotation.visibility ? {} : { visibility }),
					...collectionChange(annotation)
				});
			} else if (target) {
				await createAnnotation(documentId, {
					motivation: 'highlighting',
					body,
					visibility,
					collection_ids: collections.length > 0 ? collections.map(({ id }) => id) : undefined,
					target
				});
			}
		},
		onSuccess: onclose
	}));

	function sameIds(a: PickedCollection[], b: PickedCollection[]) {
		return a.length === b.length && a.every(({ id }, i) => id === b[i].id);
	}

	function collectionChange({ collections: before }: Annotation): AnnotationChanges {
		if (sameIds(collections, before ?? [])) {
			return {};
		}
		return collections.length > 0
			? { collection_ids: collections.map(({ id }) => id) }
			: { clear: ['collections'] };
	}

	function toggle(picked: PickedCollection) {
		collections = collections.some(({ id }) => id === picked.id)
			? collections.filter(({ id }) => id !== picked.id)
			: [...collections, picked];
	}

	const remove = createMutation(() => ({
		mutationFn: async () => {
			if (annotation) {
				await deleteAnnotation(documentId, annotation.id);
			}
		},
		onSuccess: onclose
	}));

	const pending = $derived(save.isPending || remove.isPending);
	const failure = $derived(save.error ?? remove.error);

	// Only what the user wrote asks twice before it is lost.
	function deleted() {
		if (annotation?.body && !bookmark && !confirming) {
			confirming = true;
		} else {
			remove.mutate();
		}
	}

	function pressed(event: KeyboardEvent) {
		if (event.key === 'Enter' && (event.ctrlKey || event.metaKey)) {
			event.preventDefault();
			save.mutate();
		} else if (event.key === 'Escape') {
			event.preventDefault();
			event.stopPropagation();
			onclose();
		}
	}
</script>

{#snippet ends(edge: 'start' | 'end', name: string, [earlier, later]: [string, string])}
	<div class="flex items-center gap-1" role="group" aria-label={name}>
		<span class="me-1 text-xs text-muted-foreground" aria-hidden="true">{name}</span>
		<Button
			type="button"
			size="icon-sm"
			variant="outline"
			aria-label={earlier}
			title={earlier}
			onclick={() => onstep?.(edge, 'back')}
		>
			<ChevronLeft class="rtl:-scale-x-100" />
		</Button>
		<Button
			type="button"
			size="icon-sm"
			variant="outline"
			aria-label={later}
			title={later}
			onclick={() => onstep?.(edge, 'forward')}
		>
			<ChevronRight class="rtl:-scale-x-100" />
		</Button>
	</div>
{/snippet}

<!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
<form
	bind:this={form}
	class="grid gap-3 font-sans"
	onkeydown={pressed}
	onsubmit={(event) => {
		event.preventDefault();
		save.mutate();
	}}
>
	{#if bookmark}
		<div class="grid gap-1.5">
			<Label for="{id}-body">{m.bookmark_name()}</Label>
			<Input id="{id}-body" bind:value={body} maxlength={200} />
		</div>
	{:else}
		<Textarea
			bind:value={body}
			maxlength={maxNoteLength}
			rows={2}
			class="max-h-60"
			aria-label={m.annotation_note()}
			placeholder={m.annotation_note_placeholder()}
		/>
		<div role="group" aria-label={m.collections_of_highlight()}>
			<CollectionPicker {documentId} chosen={collections} {instance} onpick={toggle} />
		</div>
	{/if}
	{#if onstep}
		<p class="sr-only" {@attach announced()}>{passage}</p>
		{#if adjusting}
			<div
				id="{id}-ends"
				role="group"
				aria-label={m.annotation_adjust()}
				class="flex flex-wrap items-center gap-x-4 gap-y-1"
			>
				{@render ends('start', m.annotation_passage_start(), [
					m.annotation_start_earlier(),
					m.annotation_start_later()
				])}
				{@render ends('end', m.annotation_passage_end(), [
					m.annotation_end_earlier(),
					m.annotation_end_later()
				])}
			</div>
		{/if}
	{/if}
	{#if failure}
		<p class="text-sm text-destructive" {@attach announced('assertive')}>
			{describe(failure, instance)}
		</p>
	{/if}
	<div data-slot="annotation-actions" class="flex flex-wrap items-center gap-1 border-t pt-2">
		{#if confirming}
			<p class="me-auto text-sm" {@attach announced()}>{m.annotation_delete_confirm()}</p>
			<Button
				type="button"
				size="sm"
				variant="ghost"
				disabled={pending}
				onclick={() => (confirming = false)}
			>
				{m.cancel()}
			</Button>
			<Button
				type="button"
				size="sm"
				variant="destructive"
				disabled={pending}
				onclick={deleted}
				{@attach (button: HTMLElement) => button.focus()}
			>
				{m.delete()}
			</Button>
		{:else}
			{#if shareable && !bookmark}
				<div class="me-1 flex items-center gap-2" title={m.annotation_public_hint({ instance })}>
					<Switch
						id="{id}-public"
						checked={visibility === 'public'}
						onCheckedChange={(checked) => (visibility = checked ? 'public' : 'private')}
					/>
					<Label for="{id}-public">{m.annotation_public_short()}</Label>
				</div>
			{/if}
			{#if onstep}
				<Button
					type="button"
					size="icon-sm"
					variant="ghost"
					aria-label={m.annotation_adjust()}
					title={m.annotation_adjust()}
					aria-expanded={adjusting}
					aria-controls={adjusting ? `${id}-ends` : undefined}
					onclick={() => (adjusting = !adjusting)}
				>
					<UnfoldHorizontal />
				</Button>
			{/if}
			{#if annotation}
				<Button
					type="button"
					size="icon-sm"
					variant="ghost"
					aria-label={m.delete()}
					title={m.delete()}
					disabled={pending}
					onclick={deleted}
				>
					<Trash2 />
				</Button>
			{/if}
			<div class="ms-auto flex gap-1">
				<Button type="button" size="sm" variant="ghost" disabled={pending} onclick={onclose}>
					{m.cancel()}
				</Button>
				<Button type="submit" size="sm" disabled={pending}>{m.save()}</Button>
			</div>
		{/if}
	</div>
</form>
