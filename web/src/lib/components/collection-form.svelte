<script lang="ts">
	import SteadyLabel from '#lib/components/steady-label.svelte';
	import { fieldErrorsOf, focusFirstInvalid } from '#lib/field-errors.js';
	import { createMutation, createQuery } from '@tanstack/svelte-query';
	import {
		type AnnotationCollection,
		type CollectionChanges,
		createCollection,
		narrowTargetOf,
		ofOneBook,
		unusedColor,
		updateCollection
	} from '#lib/annotation-collections.js';
	import { describe } from '#lib/api/errors.js';
	import { documentQuery, mySettingsQuery } from '#lib/api/queries.js';
	import CollectionFields from '#lib/components/collection-fields.svelte';
	import SwitchField from '#lib/components/switch-field.svelte';
	import * as Alert from '#lib/components/ui/alert/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as Dialog from '#lib/components/ui/dialog/index.js';
	import { titleOf } from '#lib/documents.js';
	import { m } from '#lib/paraglide/messages.js';

	let {
		open = $bindable(),
		collection,
		others = [],
		documentId,
		startOfBook,
		instance
	}: {
		open: boolean;
		/** The collection to change; a new one is created without it. */
		collection?: AnnotationCollection;
		/** The collections on screen, whose colors a new one does not start with. */
		others?: AnnotationCollection[];
		/** The book being read, which a new collection may belong to and an empty one be narrowed to. */
		documentId?: string;
		/** Whether a new collection starts as the book's own, instead of as the user's setting says. */
		startOfBook?: boolean;
		instance: string;
	} = $props();

	const settings = createQuery(mySettingsQuery);
	const id = $props.id();

	let name = $state('');
	let color = $state('');
	let oneBook = $state(false);
	let wasOpen = false;

	const wasOfOneBook = $derived(collection ? ofOneBook(collection) : false);
	const narrowTarget = $derived(collection ? narrowTargetOf(collection, documentId) : documentId);
	const scopeChangeable = $derived(wasOfOneBook || narrowTarget !== undefined);
	const narrowBook = createQuery(() => ({
		...documentQuery(narrowTarget ?? ''),
		enabled:
			open && collection !== undefined && narrowTarget !== undefined && narrowTarget !== documentId
	}));

	// Only opening fills the fields in: what refreshes behind the dialog must
	// not undo what the user typed.
	$effect(() => {
		if (open && !wasOpen) {
			name = collection?.name ?? '';
			color = collection?.color ?? unusedColor(others);
			oneBook = collection
				? wasOfOneBook
				: (startOfBook ?? settings.data?.new_collections_of_book ?? false);
			save.reset();
		}
		wasOpen = open;
	});

	const ofThisBook = $derived(
		collection === undefined ||
			(wasOfOneBook ? collection.document?.id === documentId : narrowTarget === documentId)
	);

	const scopeLabel = $derived.by(() => {
		if (ofThisBook) {
			return m.collection_only_this_book();
		}
		if (collection?.document) {
			return m.collection_only_in({ title: titleOf(collection.document) });
		}
		if (collection?.removed_document) {
			return m.collection_only_in({ title: collection.removed_document.title ?? m.untitled() });
		}
		if (!scopeChangeable) {
			return m.collection_only_one_book();
		}
		return narrowBook.data
			? m.collection_only_in({ title: titleOf(narrowBook.data) })
			: m.collection_only_its_book();
	});

	const scopeHint = $derived.by(() => {
		if (!scopeChangeable) {
			return m.collection_spans_several_books();
		}
		if (wasOfOneBook && !oneBook) {
			return m.collection_widened_hint();
		}
		return ofThisBook ? m.collection_only_this_book_hint() : m.collection_one_book_hint();
	});

	function changes(): CollectionChanges {
		const body: CollectionChanges = { name, color };
		if (oneBook !== wasOfOneBook) {
			body.scope = oneBook ? 'one_document' : 'every_document';
			if (oneBook) {
				body.document_id = narrowTarget;
			}
		}
		return body;
	}

	const save = createMutation(() => ({
		mutationFn: () =>
			collection
				? updateCollection(collection.id, changes())
				: createCollection({
						name,
						color,
						document_id: documentId && oneBook ? documentId : undefined
					}),
		onSuccess: () => (open = false)
	}));

	let form = $state<HTMLFormElement>();
	const errors = $derived(fieldErrorsOf(save.error, { 409: { name: m.collection_name_taken() } }));

	$effect(() => {
		if (save.error) {
			focusFirstInvalid(form);
		}
	});
</script>

<Dialog.Root bind:open>
	<Dialog.Content class="sm:max-w-md">
		<Dialog.Header>
			<Dialog.Title>{collection ? m.collection_edit() : m.collection_new()}</Dialog.Title>
		</Dialog.Header>
		<form
			bind:this={form}
			class="grid gap-5"
			onsubmit={(event) => {
				event.preventDefault();
				save.mutate();
			}}
		>
			<CollectionFields bind:name bind:color nameError={errors.name} />
			{#if collection || documentId}
				<SwitchField
					bind:checked={oneBook}
					id="{id}-one-book"
					label={scopeLabel}
					hint={scopeHint}
					disabled={!scopeChangeable}
				/>
			{/if}
			{#if save.error && !errors.name}
				<Alert.Root variant="destructive">
					<Alert.Description>
						{describe(save.error, instance, { 422: m.collection_spans_several_books() })}
					</Alert.Description>
				</Alert.Root>
			{/if}
			<Dialog.Footer>
				<Button variant="ghost" onclick={() => (open = false)}>
					<SteadyLabel label={m.cancel()} />
				</Button>
				<Button type="submit" disabled={save.isPending || name.trim() === ''}>
					{collection ? m.save() : m.collection_create()}
				</Button>
			</Dialog.Footer>
		</form>
	</Dialog.Content>
</Dialog.Root>
