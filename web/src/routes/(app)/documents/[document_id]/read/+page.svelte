<script lang="ts">
	import SteadyLabel from '#lib/components/steady-label.svelte';
	import ShortcutTooltip from '#lib/components/shortcut-tooltip.svelte';
	import { ariaKeys, shortcut, shownKeys } from '#lib/shortcuts.svelte.js';
	import { announce, announced } from '#lib/announcer.svelte.js';
	import SkipLink from '#lib/components/skip-link.svelte';
	import { afterNavigate, goto, pushState, replaceState } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
	import { createMutation, createQuery, keepPreviousData } from '@tanstack/svelte-query';
	import { onDestroy, tick } from 'svelte';
	import {
		BookOpenCheck,
		BookMarked,
		Bookmark,
		Check,
		ChevronLeft,
		ChevronRight,
		FileOutput,
		Highlighter,
		List,
		LoaderCircle,
		Map as MapIcon,
		Maximize,
		Type
	} from '@lucide/svelte';
	import {
		type Annotation,
		type AnnotationTarget,
		createAnnotation,
		deleteAnnotation,
		maxPassageLength,
		updateAnnotation
	} from '#lib/annotations.js';
	import { describe } from '#lib/api/errors.js';
	import { clothOf, ribbonOfCover } from '#lib/covers.js';
	import {
		coverQuery,
		documentQuery,
		meQuery,
		mySettingsQuery,
		othersAnnotationsInQuery,
		ownAnnotationsInQuery,
		ownAnnotationsQuery,
		publicSettingsQuery,
		publicationQuery,
		queryClient,
		readerProfilesQuery,
		readingQuery,
		serverQuery
	} from '#lib/api/queries.js';
	import RatingStars from '#lib/components/rating-stars.svelte';
	import { showsBook } from '#lib/book-transition.js';
	import { bookOpening, endOpening, showReadablePage } from '#lib/book-opening.svelte.js';
	import ReadingFields from '#lib/components/reading-fields.svelte';
	import * as Alert from '#lib/components/ui/alert/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as Popover from '#lib/components/ui/popover/index.js';
	import * as Sheet from '#lib/components/ui/sheet/index.js';
	import * as Tabs from '#lib/components/ui/tabs/index.js';
	import SwitchField from '#lib/components/switch-field.svelte';
	import type { Anchor } from '#lib/components/popup/popup.svelte';
	import AuthorLinks from '#lib/components/author-links.svelte';
	import { authorListOf, namesOf, titleOf } from '#lib/documents.js';
	import { m } from '#lib/paraglide/messages.js';
	import { getLocale } from '#lib/paraglide/runtime.js';
	import AnnotationList from '#lib/reader/annotation-list.svelte';
	import AnnotationPopup, { type Focus } from '#lib/reader/annotation-popup.svelte';
	import type { PickedCollection } from '#lib/reader/collection-picker.svelte';
	import AnnotationExport from '#lib/components/annotation-export.svelte';
	import BookCollections from '#lib/reader/book-collections.svelte';
	import CollectionFilter from '#lib/reader/collection-filter.svelte';
	import NotebookTabs from '#lib/reader/notebook-tabs.svelte';
	import { Book, flatten, type Heading } from '#lib/reader/book.js';
	import {
		deviceProfile,
		othersAnnotations,
		showOthersAnnotations,
		useProfile
	} from '#lib/reader/device.svelte.js';
	import ProfileChooser from '#lib/reader/profile-chooser.svelte';
	import ProfileForm from '#lib/reader/profile-form.svelte';
	import { colorsOf, isDark, palettes, typographyOf } from '#lib/reader/typography.js';
	import Reader, { type HighlightsOver, type Place } from '#lib/reader/reader.svelte';
	import { ReadingProgress } from '#lib/reader/progress.svelte.js';
	import BookMap from '#lib/reader/book-map.svelte';
	import { PageNumbers } from '#lib/reader/book-map.js';
	import { PageClock } from '#lib/reader/page-clock.js';
	import { pageTimesQuery } from '#lib/reader/page-times.js';
	import { type Position, formatProgress } from '#lib/readings.js';
	import type { components } from '#lib/api/schema.js';

	const server = createQuery(serverQuery);
	const instance = $derived(server.data?.name ?? 'lum');

	const documentId = $derived(page.params.document_id ?? '');
	const document = createQuery(() => documentQuery(documentId));
	const publication = createQuery(() => publicationQuery(documentId));
	const profiles = createQuery(readerProfilesQuery);
	const book = $derived(publication.data ? new Book(documentId, publication.data) : undefined);
	const title = $derived(document.data ? titleOf(document.data) : '');

	// A bookmark's ribbon is dyed in the cover's color, or in the cloth of the
	// cover lum draws for a book without one.
	const cover = createQuery(() => ({
		...coverQuery(documentId),
		enabled: document.data?.readable === true
	}));
	let ribbon = $state<string>();
	$effect(() => {
		const image = cover.data;
		ribbon = undefined;
		if (image) {
			ribbonOfCover(image).then((color) => (ribbon = color));
		}
	});
	const authors = $derived(document.data ? authorListOf(document.data) : []);

	const publicSettings = createQuery(publicSettingsQuery);
	const reading = createQuery(() => readingQuery(documentId));
	const readingKnown = $derived(reading.data !== undefined || reading.error !== null);

	// Where the reader opens: the place kept in the address, so a reload or
	// the back button returns to it, else where the user stopped on any
	// device.
	const addressed = {
		unitId: page.url.searchParams.get('unit') ?? undefined,
		at: Number(page.url.searchParams.get('at') ?? Number.NaN),
		cfi: page.url.searchParams.get('cfi') ?? undefined
	};
	const start = $derived.by(() => {
		const saved = reading.data?.position;
		if (addressed.unitId || !saved) {
			return addressed;
		}
		return { unitId: saved.unit_id, at: saved.progression, cfi: saved.cfi, text: saved.text };
	});

	let tracker: ReadingProgress | undefined = $state();
	$effect(() => {
		if (readingKnown && !tracker) {
			tracker = new ReadingProgress(documentId, reading.data);
		}
	});
	// Only a place the address gave can differ from the server's on opening.
	let comparedOnOpening = !addressed.unitId;

	let reader: Reader | undefined = $state();
	let place = $state<Place | undefined>();
	let failure = $state<unknown>();
	let contentsOpen = $state(false);
	let mapOpen = $state(false);
	const numbers = $derived(book ? new PageNumbers(book.readingOrder) : undefined);
	const pageShown = $derived(place && numbers ? numbers.pageAt(place.index, place.at) : undefined);
	const pageTimes = createQuery(() => ({
		...pageTimesQuery(documentId, numbers?.total ?? 0),
		enabled: mapOpen && numbers !== undefined
	}));
	// The time spent on each page, for the book's map, starts with the page
	// shown and stops while the reader is hidden.
	let clock: PageClock | undefined;
	$effect(() => {
		const started = new PageClock(documentId);
		clock = started;
		return () => started.send(true);
	});
	$effect(() => {
		if (pageShown !== undefined) {
			clock?.at(pageShown);
		}
	});
	$effect(() => {
		if (place) {
			showReadablePage();
		} else if (failure || publication.error || document.error || profiles.error || asking) {
			endOpening();
		}
	});

	// Leaving the reader takes it out of the history, so the browser's back
	// button then leads where the document was opened from, never into the
	// reader again.
	const documentPage = $derived(
		resolve('/(app)/documents/[document_id]', { document_id: documentId })
	);
	let openedFromBook = $state<boolean | undefined>();
	afterNavigate(({ from }) => {
		openedFromBook ??= showsBook(documentId, from?.route.id ?? '', from?.params?.document_id);
	});

	// Every jump inside the book adds an entry to the history, so leaving
	// steps back over all of them.
	const depth = $derived(page.state.readerDepth ?? 0);
	let leaving = false;

	function leave(event: MouseEvent) {
		if (event.metaKey || event.ctrlKey || event.shiftKey || event.button !== 0) {
			return;
		}
		event.preventDefault();
		if (openedFromBook) {
			history.go(-(depth + 1));
		} else if (depth > 0) {
			leaving = true;
			history.go(-depth);
		} else {
			goto(documentPage, { replaceState: true });
		}
	}

	// Following a link or an entry of the contents keeps the place it leaves
	// in the history, so the browser's back button returns to it, as a finger
	// kept between the pages of a printed book would.
	function jumped() {
		pushState(page.url.href, { readerDepth: depth + 1 });
	}

	function returned() {
		if (leaving) {
			leaving = false;
			goto(documentPage, { replaceState: true });
			return;
		}
		const params = new URL(location.href).searchParams;
		const unitId = params.get('unit');
		const at = Number(params.get('at') ?? 0);
		if (unitId && location.pathname === page.url.pathname) {
			reader?.goToPlace(unitId, Number.isNaN(at) ? 0 : at);
		}
	}

	const progress = $derived(book && place ? book.progress(place.lastIndex, place.end) : 0);
	const heading = $derived(book && place ? book.headingAt(place.index) : undefined);
	const percent = $derived(
		new Intl.NumberFormat(getLocale(), { style: 'percent', maximumFractionDigits: 0 }).format(
			progress
		)
	);

	const me = createQuery(meQuery);
	const mySettings = createQuery(mySettingsQuery);
	const annotationsShareable = $derived(
		publicSettings.data?.annotations.visibility === 'user_choice'
	);

	// The annotations of the chapter shown, or, since a PDF's pages are small
	// and pass quickly, of the blocks of pages around it.
	const PAGES_PER_BLOCK = 20;
	const PAGES_AROUND = 4;
	const unitsAround = $derived.by(() => {
		if (!book || !place) {
			return '';
		}
		const span = book.fixed
			? [
					Math.floor(Math.max(0, place.index - PAGES_AROUND) / PAGES_PER_BLOCK) * PAGES_PER_BLOCK,
					Math.ceil((place.index + PAGES_AROUND) / PAGES_PER_BLOCK) * PAGES_PER_BLOCK
				]
			: [place.index, place.index + 1];
		return JSON.stringify(book.readingOrder.slice(...span).map(({ id }) => id));
	});
	const unitIds = $derived<string[]>(unitsAround ? JSON.parse(unitsAround) : []);
	const ownAnnotations = createQuery(() => ({
		...ownAnnotationsInQuery(documentId, unitIds),
		placeholderData: keepPreviousData
	}));
	const ownInBook = createQuery(() => ownAnnotationsQuery(documentId, mapOpen));
	const showsOthers = $derived(annotationsShareable && othersAnnotations.shown);
	const othersNearby = createQuery(() =>
		othersAnnotationsInQuery(documentId, unitIds, showsOthers)
	);
	const annotations = $derived([
		...(ownAnnotations.data ?? []),
		...(showsOthers ? (othersNearby.data ?? []) : [])
	]);

	let focus = $state.raw<Focus | undefined>();
	let annotationsOpen = $state(false);
	let bookmarksOpen = $state(false);
	let collectionIds = $state.raw<string[]>([]);
	let groupTabbed = $state(true);
	let groupTabs = $state(0);
	let filteringGroups = $state(false);
	let annotationsTab = $state('highlights');
	let exporting = $state(false);
	let bookmarksShown = $state.raw<Annotation[]>([]);
	const formOpen = $derived(
		focus?.kind === 'passage'
			? focus.writing
			: focus?.kind === 'annotation' && focus.annotation.user.id === me.data?.id
	);
	let unsaved = $state(false);

	// What the user changed and did not save yet stays open whatever they
	// select. A form they only opened gives way to a new selection, so a part of
	// a highlight can be selected right after clicking it.
	function selected(target?: AnnotationTarget, anchor?: Anchor, over?: HighlightsOver) {
		if (unsaved) {
			return;
		}
		if (target && anchor) {
			hintSelection(focus);
			const same = [...(over?.same ?? [])].sort((a, b) => a.created_at.localeCompare(b.created_at));
			const overlapping = over?.overlapping ?? [];
			focus = {
				kind: 'passage',
				anchor,
				target,
				selected: true,
				writing: false,
				same,
				overlapping
			};
		} else if (focus?.kind === 'passage' && focus.selected && !focus.writing) {
			focus = undefined;
		}
	}

	// A screen reader user does not see the popup a selection opens, so they
	// hear once, as a selection starts, which keys act on it.
	function hintSelection(before: Focus | undefined) {
		const keys = { highlight: shownKeys('highlight'), note: shownKeys('note') };
		if (before?.kind !== 'passage' && keys.highlight && keys.note) {
			announce(m.reader_selected_hint({ highlight: keys.highlight, note: keys.note }));
		}
	}

	function unfocus() {
		if (focus?.kind === 'passage') {
			reader?.unselect();
		}
		// What had focus in the popup is gone; the book takes it back.
		if (focus && globalThis.document.activeElement === globalThis.document.body) {
			globalThis.document.getElementById('book')?.focus();
		}
		focus = undefined;
		unsaved = false;
		adjustFailure = undefined;
		adjustedTooLong = false;
		reader?.emphasize(null);
	}

	// The user's own highlight, once opened, can be stretched or narrowed from
	// its ends, which the reader shows while it is open.
	const adjustable = $derived(
		focus?.kind === 'annotation' &&
			focus.annotation.motivation === 'highlighting' &&
			focus.annotation.user.id === me.data?.id
			? focus.annotation.id
			: null
	);
	$effect(() => reader?.adjust(adjustable));
	/** The passage the open highlight marks now, and where it is, once the user moved its ends. */
	let adjusted = $state.raw<{ focus: Focus; target: AnnotationTarget; anchor?: Anchor }>();
	const adjustedHere = $derived(adjusted?.focus === focus ? adjusted : undefined);
	let draggingEnd = $state(false);
	/** The room the handles take above and below the passage, which the popup leaves free. */
	const handleRoom = 24;
	const popupAnchor = $derived.by(() => {
		const anchor = adjustedHere?.anchor ?? focus?.anchor;
		return anchor && adjustable
			? { ...anchor, top: anchor.top - handleRoom, bottom: anchor.bottom + handleRoom }
			: anchor;
	});
	let adjustFailure = $state<unknown>();
	let adjustedTooLong = $state(false);
	let nextAdjustment: { id: string; target: AnnotationTarget } | undefined;
	let savingAdjustment = false;

	// Saves one change at a time, and of those that come meanwhile only the
	// last, so the passage saved is always the one the user ended on.
	async function saveAdjusted(annotationId: string, target: AnnotationTarget, anchor?: Anchor) {
		adjustFailure = undefined;
		adjustedTooLong = (target.exact?.length ?? 0) > maxPassageLength;
		if (adjustedTooLong) {
			reader?.adjust(annotationId);
			return;
		}
		if (focus) {
			adjusted = { focus, target, anchor: anchor ?? adjustedHere?.anchor };
		}
		nextAdjustment = { id: annotationId, target };
		if (savingAdjustment) {
			return;
		}
		savingAdjustment = true;
		try {
			while (nextAdjustment) {
				const { id, target } = nextAdjustment;
				nextAdjustment = undefined;
				await updateAnnotation(documentId, id, { target });
			}
		} catch (error) {
			nextAdjustment = undefined;
			adjustFailure = error;
			adjusted = undefined;
			reader?.adjust(annotationId);
		} finally {
			savingAdjustment = false;
		}
	}

	function openAnnotations(opened: Annotation[], anchor: Anchor) {
		if (unsaved) {
			return;
		}
		focus =
			opened.length === 1
				? { kind: 'annotation', anchor, annotation: opened[0] }
				: { kind: 'annotations', anchor, annotations: opened };
	}

	function openAnnotation({ target }: Annotation) {
		jumped();
		reader?.goToPlace(target.unit_id, target.progression, {
			cfi: target.cfi,
			text: target.exact
		});
		annotationsOpen = false;
		bookmarksOpen = false;
	}

	const list = $derived(
		book && {
			book,
			userId: me.data?.id,
			shareable: annotationsShareable,
			instance,
			onopen: openAnnotation
		}
	);

	const toggleBookmark = createMutation(() => ({
		mutationFn: async () => {
			if (bookmarksShown.length > 0) {
				await Promise.all(bookmarksShown.map(({ id }) => deleteAnnotation(documentId, id)));
			} else if (book && place) {
				await createAnnotation(documentId, {
					motivation: 'bookmarking',
					target: {
						unit_id: place.unitId,
						cfi: place.cfi || undefined,
						exact: place.text || undefined,
						progression: place.at,
						total_progression: book.progress(place.index, place.at)
					}
				});
			}
		},
		onError: (error: unknown) => (bookmarkFailure = error)
	}));
	let bookmarkFailure = $state<unknown>();

	// A bookmark taken off by pulling its ribbon back up can be put back
	// (DESIGN.md R80, R114).
	let removed = $state<{ items: Annotation[]; message: string }>({ items: [], message: '' });
	let removedTimer: ReturnType<typeof setTimeout> | undefined;

	async function removeWithUndo(items: Annotation[], message: string) {
		bookmarkFailure = undefined;
		try {
			await Promise.all(items.map(({ id }) => deleteAnnotation(documentId, id)));
		} catch (error) {
			bookmarkFailure = error;
			return;
		}
		removed = { items, message };
		announce(message);
		clearTimeout(removedTimer);
		removedTimer = setTimeout(() => (removed = { items: [], message: '' }), 10_000);
	}

	const removeBookmarks = (bookmarks: Annotation[]) =>
		removeWithUndo(bookmarks, m.bookmark_removed());

	async function undoRemoval() {
		const restored = removed.items;
		removed = { items: [], message: '' };
		clearTimeout(removedTimer);
		try {
			await Promise.all(
				restored.map(({ motivation, target, body, visibility, collections }) =>
					createAnnotation(documentId, {
						motivation,
						body: body || undefined,
						visibility,
						collection_ids: collections?.length ? collections.map(({ id }) => id) : undefined,
						target: {
							unit_id: target.unit_id,
							cfi: target.cfi || undefined,
							exact: target.exact || undefined,
							progression: target.progression,
							total_progression: target.total_progression
						}
					})
				)
			);
		} catch (error) {
			bookmarkFailure = error;
		}
	}

	function placed(reached: Place) {
		// Opening a phone's keyboard moves the page too, which must not close the
		// form it was opened for.
		if (!formOpen) {
			focus = undefined;
		}
		bookmarkFailure = undefined;
		announcePage(place, reached);
		place = reached;
		const url = new URL(page.url.href);
		url.searchParams.set('unit', reached.unitId);
		url.searchParams.set('at', reached.at.toFixed(4));
		url.searchParams.delete('cfi');
		replaceState(url, page.state);

		const position = positionOf(reached);
		if (!position) {
			return;
		}
		if (!comparedOnOpening) {
			comparedOnOpening = true;
			tracker?.compare(position, pagesOf(reached), false);
		}
		tracker?.placed(position);
	}

	// A screen reader hears the page it turned to, as a printed book shows
	// its number, though not the one the book opens at, which it reads anyway.
	function announcePage(from: Place | undefined, to: Place) {
		if (!from || !profile?.announce_pages.value || !book || !to.page || !to.pages) {
			return;
		}
		if (from.unitId === to.unitId && from.page === to.page) {
			return;
		}
		const pages = { page: to.page, pages: to.pages };
		announce(
			book.fixed
				? m.reader_page_of(pages)
				: m.reader_page_in_chapter({ ...pages, chapter: book.headingAt(to.index)?.title ?? title })
		);
	}

	// The end of the book is the end of its last unit in reading order:
	// notes and appendices outside it are not read through.
	function positionOf(reached: Place): Position | undefined {
		if (!book) {
			return undefined;
		}
		const atEnd = book.neighbor(reached.lastIndex, 1) === undefined && reached.end >= 0.999;
		return {
			unit_id: reached.unitId,
			cfi: reached.cfi || undefined,
			text: reached.text || undefined,
			progression: Math.min(1, Math.max(0, reached.at)),
			total_progression: atEnd ? 1 : Math.min(book.progress(reached.lastIndex, reached.end), 0.999)
		};
	}

	/** The pages on screen when it shows several at once. */
	function pagesOf({ index, lastIndex }: Place): string[] {
		return index === lastIndex || !book
			? []
			: book.readingOrder.slice(index, lastIndex + 1).map(({ id }) => id);
	}

	// Another device may have read on while this page was hidden; saving
	// waits for the user to say which place to keep.
	function visibilityChanged() {
		if (globalThis.document.visibilityState === 'hidden') {
			tracker?.flush();
			clock?.pause();
			clock?.send(true);
		} else if (place) {
			clock?.resume();
			const position = positionOf(place);
			if (position) {
				tracker?.compare(position, pagesOf(place), true);
			}
		}
	}

	onDestroy(() => tracker?.flush());

	function goElsewhere() {
		const saved = tracker?.elsewhere?.position;
		tracker?.stay();
		if (saved) {
			jumped();
			reader?.goToPlace(saved.unit_id, saved.progression, { cfi: saved.cfi, text: saved.text });
		}
	}

	const elsewhere = $derived.by(() => {
		const saved = tracker?.elsewhere?.position;
		const index = saved && book ? book.indexOf(saved.unit_id) : -1;
		if (!saved || !book || index < 0) {
			return undefined;
		}
		return {
			place: book.headingAt(index)?.title ?? title,
			progress: formatProgress(saved.total_progression)
		};
	});

	// The notice that the end marked the book as read goes away by itself,
	// unless the pointer rests on it.
	const FINISHED_NOTICE = 10_000;
	let finishedTimer: ReturnType<typeof setTimeout> | undefined;
	$effect(() => {
		if (tracker?.finished) {
			clearTimeout(finishedTimer);
			finishedTimer = setTimeout(dismissFinished, FINISHED_NOTICE);
		}
	});

	function dismissFinished() {
		if (tracker) {
			tracker.finished = undefined;
		}
	}

	let readingOpen = $state(false);
	const shareable = $derived(publicSettings.data?.reading.visibility === 'user_choice');

	type Profile = components['schemas']['ProfileDto'];

	// The profile this device reads with. A device without one, or whose
	// profile was deleted elsewhere, asks for one before the book opens.
	const profile = $derived((profiles.data?.items ?? []).find(({ id }) => id === deviceProfile.id));
	const typography = $derived(profile && typographyOf(profile));
	const colors = $derived(typography ? colorsOf(typography) : palettes.paper);
	let choosing = $state(false);
	let settingsOpen = $state(false);
	const asking = $derived(profiles.data !== undefined && (!profile || choosing));

	// The interface hides to leave only the book, and every way back stays at
	// hand: its key, Escape, a click in the middle of the page, and a button
	// the Tab key reaches first, so no keyboard or screen reader user is
	// left without it (R1, R22, R89).
	let bare = $state(false);
	let bareHint = $state(false);
	let openedWith: string | undefined;
	const HINT_SHOWN = 6000;
	// Once seen, the hint would only cover the text of whoever hides the bars often.
	let hinted = false;
	let hintTimer: ReturnType<typeof setTimeout> | undefined;

	$effect(() => {
		if (profile && profile.id !== openedWith) {
			openedWith = profile.id;
			if (profile.hide_interface.value) {
				hideInterface(false);
			} else {
				bare = false;
			}
		}
	});

	/** Hides the interface and says how to bring it back, moving focus to the book when it was on the button pressed. */
	async function hideInterface(moveFocus = true) {
		bare = true;
		if (hinted) {
			announce(hiddenHint());
		} else {
			hinted = true;
			bareHint = true;
			clearTimeout(hintTimer);
			hintTimer = setTimeout(() => (bareHint = false), HINT_SHOWN);
		}
		await tick();
		if (moveFocus) {
			globalThis.document.getElementById('book')?.focus();
		}
	}

	function hiddenHint(): string {
		if (window.matchMedia('(pointer: coarse)').matches) {
			return m.reader_interface_hidden_touch();
		}
		const keys = shownKeys('interface');
		return keys ? m.reader_interface_hidden({ keys }) : m.reader_interface_hidden_no_key();
	}

	async function showInterface() {
		if (!bare) {
			return;
		}
		const focused = globalThis.document.activeElement;
		bare = false;
		bareHint = false;
		announce(m.reader_interface_shown());
		await tick();
		if (!focused || focused === globalThis.document.body || !focused.isConnected) {
			globalThis.document.getElementById('reader-interface')?.focus();
		}
	}

	// A panel opened by its key while the interface is hidden brings it back,
	// so focus has the panel's button to return to.
	$effect(() => {
		if (contentsOpen || mapOpen || annotationsOpen || bookmarksOpen || settingsOpen) {
			bare = false;
		}
	});

	onDestroy(() => clearTimeout(hintTimer));

	function chosen(chosenProfile: Profile) {
		queryClient.setQueryData(readerProfilesQuery().queryKey, (listed: typeof profiles.data) =>
			listed && !(listed.items ?? []).some(({ id }) => id === chosenProfile.id)
				? {
						...listed,
						total_count: listed.total_count + 1,
						items: [...(listed.items ?? []), chosenProfile]
					}
				: listed
		);
		useProfile(chosenProfile.id);
		choosing = false;
	}

	function open(heading: Heading) {
		if (heading.unit_id) {
			jumped();
			reader?.goTo(heading.unit_id, heading.fragment ?? '');
			contentsOpen = false;
			mapOpen = false;
		}
	}

	function openPage(shown: number) {
		const unit = numbers && book ? book.readingOrder[numbers.placeOf(shown).index] : undefined;
		if (unit) {
			jumped();
			reader?.goToPlace(unit.id, numbers!.placeOf(shown).at);
			mapOpen = false;
		}
	}

	function chapter(step: 1 | -1) {
		if (!book || !place) {
			return;
		}
		const entries = flatten(publication.data?.table_of_contents ?? []).filter(
			(entry) => entry.unit_id && book!.indexOf(entry.unit_id) >= 0
		);
		const current = heading ? entries.indexOf(heading) : -1;
		const to =
			step > 0
				? (entries
						.slice(current + 1)
						.find((entry) => book!.indexOf(entry.unit_id!) > place!.index) ?? entries[current + 1])
				: entries[current - 1];
		if (to) {
			open(to);
		}
	}

	// The user's own highlights and notes, and others' when shown, in the
	// order of their passages, which the keyboard moves through.
	const ordered = $derived(
		annotations
			.filter(({ motivation }) => motivation === 'highlighting')
			.map((annotation) => ({
				annotation,
				key: [book?.indexOf(annotation.target.unit_id) ?? 0, annotation.target.progression ?? 0]
			}))
			.sort((a, b) => a.key[0] - b.key[0] || a.key[1] - b.key[1])
	);
	let reached = $state.raw<{ annotation: Annotation; anchor?: Anchor }>();

	function reachAnnotation(step: 1 | -1) {
		if (!place) {
			return;
		}
		const index = ordered.findIndex(({ annotation }) => annotation.id === reached?.annotation.id);
		const here = [place.index, place.at];
		const before = (key: number[]) =>
			key[0] < here[0] || (key[0] === here[0] && key[1] < here[1] - 1e-4);
		const next =
			index >= 0
				? ordered[index + step]
				: step > 0
					? ordered.find(({ key }) => !before(key))
					: ordered.findLast(({ key }) => before(key));
		if (!next) {
			announce(step > 0 ? m.reader_no_annotation_after() : m.reader_no_annotation_before());
			return;
		}
		reached = { annotation: next.annotation };
		reader?.reach(next.annotation);
	}

	function reachedAnnotation(annotation: Annotation, anchor?: Anchor) {
		reached = { annotation, anchor };
		const passage = sentence(shortened(annotation.target.exact ?? '', 200));
		const own = annotation.user.id === me.data?.id;
		const groups = own ? (annotation.collections ?? []).map(({ name }) => name) : [];
		const parts = [
			groups.length > 0
				? m.reader_reached_highlight_in({ groups: namesOf(groups), passage })
				: m.reader_reached_highlight({ passage }),
			own ? '' : m.reader_reached_by({ who: annotation.user.name || annotation.user.username }),
			annotation.body
				? m.reader_reached_note({ note: sentence(shortened(annotation.body, 300)) })
				: '',
			shownKeys('open_annotation')
				? m.reader_reached_open({ keys: shownKeys('open_annotation')! })
				: ''
		];
		announce(parts.filter(Boolean).join(' '));
	}

	// Each part ends a sentence, so a screen reader pauses before the next.
	function sentence(text: string): string {
		return /[.!?…]$/.test(text) ? text : `${text}.`;
	}

	function shortened(text: string, length: number): string {
		const flat = text.replace(/\s+/g, ' ').trim();
		return flat.length > length ? `${flat.slice(0, length - 1)}…` : flat;
	}

	const highlightSelected = createMutation(() => ({
		mutationFn: (target: AnnotationTarget) =>
			createAnnotation(documentId, {
				motivation: 'highlighting',
				target
			}),
		onSuccess: () => {
			unfocus();
			announce(m.reader_highlighted());
		},
		onError: (error: unknown) => announce(describe(error, instance), 'assertive')
	}));

	$effect(() => shortcut('next_annotation', () => reachAnnotation(1)));
	$effect(() => shortcut('previous_annotation', () => reachAnnotation(-1)));
	$effect(() =>
		shortcut('open_annotation', () => {
			const anchor = reached?.anchor ?? bookAnchor();
			if (reached && anchor) {
				openAnnotations([reached.annotation], anchor);
			}
		})
	);
	$effect(() =>
		shortcut('highlight', () => {
			if (
				focus?.kind === 'passage' &&
				!focus.writing &&
				focus.same.length === 0 &&
				(focus.target.exact?.length ?? 0) <= maxPassageLength &&
				!highlightSelected.isPending
			) {
				highlightSelected.mutate(focus.target);
			}
		})
	);
	$effect(() =>
		shortcut('note', () => {
			if (focus?.kind === 'passage' && !focus.writing) {
				focus = { ...focus, writing: true };
			}
		})
	);
	$effect(() => shortcut('preview', () => reader?.enterPreview()));
	$effect(() => shortcut('interface', () => (bare ? showInterface() : hideInterface())));

	/** The top of the book, where a popup goes when its passage is not on screen. */
	function bookAnchor(): Anchor | undefined {
		const box = globalThis.document.getElementById('book')?.getBoundingClientRect();
		return (
			box && { left: box.left + 16, top: box.top + 16, right: box.left + 16, bottom: box.top + 16 }
		);
	}

	$effect(() => shortcut('next_chapter', () => chapter(1)));
	$effect(() => shortcut('previous_chapter', () => chapter(-1)));
	$effect(() => shortcut('contents', () => (contentsOpen = true)));
	$effect(() => shortcut('book_map', () => (mapOpen = true)));
	$effect(() => shortcut('annotations', () => (annotationsOpen = true)));
	$effect(() => shortcut('bookmarks', () => (bookmarksOpen = true)));
	$effect(() => shortcut('profiles', () => profile && (settingsOpen = true)));
	$effect(() =>
		shortcut('bookmark', () => {
			if (place && ownAnnotations.data && !toggleBookmark.isPending) {
				toggleBookmark.mutate();
			}
		})
	);

	function pressed(event: KeyboardEvent) {
		// A key handed on by the book's frame comes from the window itself.
		const target = event.target instanceof Element ? event.target : null;
		if (
			contentsOpen ||
			mapOpen ||
			annotationsOpen ||
			bookmarksOpen ||
			target?.closest('input, textarea, [role="dialog"]')
		) {
			return;
		}
		if (event.key === 'Escape') {
			const closed = reader?.closePreviews() ?? false;
			if (target?.closest('[data-preview]')) {
				globalThis.document.getElementById('book')?.focus();
			}
			if (!closed && !focus) {
				showInterface();
			}
			unfocus();
		} else if (event.key === 'ArrowRight' || event.key === 'PageDown') {
			event.preventDefault();
			reader?.next();
		} else if (event.key === 'ArrowLeft' || event.key === 'PageUp') {
			event.preventDefault();
			reader?.previous();
		}
	}
</script>

<svelte:head>
	<title>{title || m.documents()} · {instance}</title>
</svelte:head>

<svelte:window onkeydown={pressed} onpopstate={returned} />
<svelte:document onvisibilitychange={visibilityChanged} />

{#snippet contents(headings: Heading[])}
	<ol class="grid gap-1">
		{#each headings as entry, i (i)}
			<li>
				{#if entry.unit_id}
					<button
						class={[
							'w-full rounded-md px-2 py-1.5 text-left hover:bg-accent',
							entry === heading && 'font-medium'
						]}
						aria-current={entry === heading ? 'location' : undefined}
						onclick={() => open(entry)}
					>
						{entry.title}
					</button>
				{:else}
					<span class="block px-2 py-1.5 text-muted-foreground">{entry.title}</span>
				{/if}
				{#if entry.children?.length}
					<div class="ps-4">{@render contents(entry.children)}</div>
				{/if}
			</li>
		{/each}
	</ol>
{/snippet}

<div
	data-slot="reader"
	class={[
		'flex h-svh flex-col bg-(--bench) text-(--reader-text)',
		isDark(colors.background) && 'dark'
	]}
	style:--reader-background={colors.background}
	style:--reader-text={colors.text}
	style:--focus-ring={colors.text}
	style:--reader-panel="color-mix(in srgb, {colors.background}
	{isDark(colors.background) ? 90 : 35}%, white)"
>
	<SkipLink target="book" label={m.skip_to_book()} />
	{#if bare}
		<h1 class="sr-only">{title}</h1>
		<Button
			variant="outline"
			class="sr-only z-50 bg-(--reader-panel) shadow-lg focus:not-sr-only focus:fixed focus:top-2 focus:left-2 focus:px-4 focus:py-2"
			aria-keyshortcuts={ariaKeys('interface')}
			onclick={showInterface}
		>
			<SteadyLabel label={m.reader_show_interface()} />
		</Button>
	{/if}
	<header
		data-slot="reader-bar"
		class="flex h-(--bar-height) shrink-0 items-center gap-2 border-b border-current/15 px-2 max-sm:gap-0 max-sm:px-1 sm:px-4 touch-phone:justify-between"
		hidden={bare}
	>
		<Button
			variant="ghost"
			size="icon-sm"
			href={documentPage}
			onclick={leave}
			aria-label={m.reader_close()}
		>
			<ChevronLeft />
		</Button>
		<div class="min-w-0 flex-1 truncate text-sm touch-phone:sr-only">
			{#if !bare}<h1 class="inline font-medium">{title}</h1>{/if}
			{#if authors.length > 0}<span class="text-current/80 touch-phone:hidden">
					· <AuthorLinks {authors} class="hover:text-current" />
				</span>{/if}
		</div>

		<ShortcutTooltip
			action="bookmark"
			label={bookmarksShown.length > 0 ? m.bookmark_remove() : m.bookmark_add()}
		>
			{#snippet trigger(hint)}
				<Button
					{...hint}
					variant="ghost"
					size="icon-sm"
					aria-label={bookmarksShown.length > 0 ? m.bookmark_remove() : m.bookmark_add()}
					aria-pressed={bookmarksShown.length > 0}
					aria-keyshortcuts={ariaKeys('bookmark')}
					disabled={!place || !ownAnnotations.data || toggleBookmark.isPending}
					onclick={() => toggleBookmark.mutate()}
				>
					<Bookmark class={[bookmarksShown.length > 0 && 'fill-current']} />
				</Button>
			{/snippet}
		</ShortcutTooltip>

		<Sheet.Root bind:open={bookmarksOpen}>
			<ShortcutTooltip action="bookmarks" label={m.bookmarks()}>
				{#snippet trigger(hint)}
					<Sheet.Trigger {...hint}>
						{#snippet child({ props })}
							<Button
								{...props}
								variant="ghost"
								size="icon-sm"
								aria-label={m.bookmarks()}
								aria-keyshortcuts={ariaKeys('bookmarks')}
							>
								<BookMarked />
							</Button>
						{/snippet}
					</Sheet.Trigger>
				{/snippet}
			</ShortcutTooltip>
			<Sheet.Content side="left" class="overflow-y-auto data-[side=left]:sm:max-w-md">
				<Sheet.Header>
					<Sheet.Title>{m.bookmarks()}</Sheet.Title>
				</Sheet.Header>
				{#if list}
					<div class="px-4 pb-4 text-sm">
						<AnnotationList
							{...list}
							filters={{ owner: 'me', motivation: 'bookmarking' }}
							empty={m.bookmarks_empty()}
						/>
					</div>
				{/if}
			</Sheet.Content>
		</Sheet.Root>

		<Sheet.Root bind:open={annotationsOpen}>
			<ShortcutTooltip action="annotations" label={m.annotations()}>
				{#snippet trigger(hint)}
					<Sheet.Trigger {...hint}>
						{#snippet child({ props })}
							<Button
								{...props}
								variant="ghost"
								size="icon-sm"
								aria-label={m.annotations()}
								aria-keyshortcuts={ariaKeys('annotations')}
							>
								<Highlighter />
							</Button>
						{/snippet}
					</Sheet.Trigger>
				{/snippet}
			</ShortcutTooltip>
			<Sheet.Content side="left" class="overflow-y-auto data-[side=left]:sm:max-w-md">
				<Sheet.Header>
					<Sheet.Title>{m.annotations()}</Sheet.Title>
				</Sheet.Header>
				{#if list}
					<Tabs.Root bind:value={annotationsTab} class="px-4 pb-4 text-sm">
						<Tabs.List class="w-full">
							<Tabs.Trigger value="highlights" class="px-1">
								{m.annotations_highlights()}
							</Tabs.Trigger>
							<Tabs.Trigger value="collections" class="px-1">{m.collections_short()}</Tabs.Trigger>
							{#if annotationsShareable}
								<Tabs.Trigger value="others" class="px-1">{m.annotations_others()}</Tabs.Trigger>
							{/if}
						</Tabs.List>
						<Tabs.Content value="highlights" class="grid gap-5 pt-3">
							<div data-slot="notebook" class="grid gap-0">
								<NotebookTabs
									{documentId}
									bind:chosen={collectionIds}
									bind:tabbed={groupTabbed}
									bind:count={groupTabs}
								/>
								<div data-slot="notebook-page" class="grid gap-4 rounded-tr-md rounded-b-md p-3">
									{#if groupTabs > 1 || !groupTabbed}
										<details
											bind:open={
												() => filteringGroups || !groupTabbed, (open) => (filteringGroups = open)
											}
										>
											<summary class="w-fit cursor-pointer py-1 text-muted-foreground">
												{m.notebook_more_groups()}
											</summary>
											<div class="pt-2">
												<CollectionFilter {documentId} bind:chosen={collectionIds} />
											</div>
										</details>
									{/if}
									<AnnotationList
										{...list}
										filters={{
											owner: 'me',
											motivation: 'highlighting',
											collection_id: collectionIds.length > 0 ? collectionIds : undefined
										}}
										empty={collectionIds.length > 0
											? m.annotations_none_in_collections()
											: m.annotations_empty()}
									/>
								</div>
							</div>
						</Tabs.Content>
						<Tabs.Content value="collections" class="grid gap-6 pt-3">
							<BookCollections
								{documentId}
								{instance}
								onshow={({ id }) => {
									collectionIds = [id];
									annotationsTab = 'highlights';
								}}
							/>
						</Tabs.Content>
						{#if annotationsShareable}
							<Tabs.Content value="others" class="grid gap-5 pt-3">
								<SwitchField
									bind:checked={() => othersAnnotations.shown, showOthersAnnotations}
									id="others-annotations"
									label={m.annotations_others_show()}
									hint={m.annotations_others_show_hint()}
								/>
								<div>
									<AnnotationList
										{...list}
										filters={{ owner: 'others' }}
										empty={m.annotations_others_empty()}
									/>
								</div>
							</Tabs.Content>
						{/if}
					</Tabs.Root>
					<div class="border-t px-4 py-3">
						<Button variant="ghost" size="sm" onclick={() => (exporting = true)}>
							<FileOutput /><SteadyLabel label={m.annotations_export_book()} />
						</Button>
					</div>
				{/if}
			</Sheet.Content>
		</Sheet.Root>

		<AnnotationExport bind:open={exporting} {documentId} {instance} />

		<Popover.Root bind:open={readingOpen}>
			<Popover.Trigger disabled={!reading.data}>
				{#snippet child({ props })}
					<Button {...props} variant="ghost" size="icon-sm" aria-label={m.your_reading()}>
						<BookOpenCheck />
					</Button>
				{/snippet}
			</Popover.Trigger>
			<Popover.Content align="end" class="w-80">
				{#if reading.data}
					<div class="grid gap-4">
						<p class="font-medium">{m.your_reading()}</p>
						<ReadingFields {documentId} reading={reading.data} {shareable} {instance} />
					</div>
				{/if}
			</Popover.Content>
		</Popover.Root>

		<Sheet.Root bind:open={contentsOpen}>
			<ShortcutTooltip action="contents" label={m.reader_contents()}>
				{#snippet trigger(hint)}
					<Sheet.Trigger {...hint}>
						{#snippet child({ props })}
							<Button
								{...props}
								variant="ghost"
								size="icon-sm"
								aria-label={m.reader_contents()}
								aria-keyshortcuts={ariaKeys('contents')}
							>
								<List />
							</Button>
						{/snippet}
					</Sheet.Trigger>
				{/snippet}
			</ShortcutTooltip>
			<Sheet.Content side="left" class="overflow-y-auto">
				<Sheet.Header>
					<Sheet.Title>{m.reader_contents()}</Sheet.Title>
				</Sheet.Header>
				<nav class="px-2 pb-4 text-sm" aria-label={m.reader_contents()}>
					{#if publication.data?.table_of_contents?.length}
						{@render contents(publication.data.table_of_contents)}
					{:else}
						<p class="px-2 text-muted-foreground">{m.reader_contents_empty()}</p>
					{/if}
				</nav>
			</Sheet.Content>
		</Sheet.Root>

		<Sheet.Root bind:open={mapOpen}>
			<ShortcutTooltip action="book_map" label={m.book_map()}>
				{#snippet trigger(hint)}
					<Sheet.Trigger {...hint} disabled={!book}>
						{#snippet child({ props })}
							<Button
								{...props}
								variant="ghost"
								size="icon-sm"
								aria-label={m.book_map()}
								aria-keyshortcuts={ariaKeys('book_map')}
							>
								<MapIcon />
							</Button>
						{/snippet}
					</Sheet.Trigger>
				{/snippet}
			</ShortcutTooltip>
			<Sheet.Content side="left" class="overflow-y-auto data-[side=left]:sm:max-w-2xl">
				<Sheet.Header>
					<Sheet.Title>{m.book_map()}</Sheet.Title>
				</Sheet.Header>
				<div class="px-4 pb-6 text-sm">
					{#if book}
						<BookMap
							{book}
							{title}
							times={pageTimes.data ?? new Map()}
							page={pageShown}
							share={reading.data?.position?.total_progression ?? 0}
							annotations={ownInBook.data ?? []}
							onopen={open}
							onpage={openPage}
						/>
					{/if}
				</div>
			</Sheet.Content>
		</Sheet.Root>

		<ShortcutTooltip action="interface" label={m.reader_hide_interface()}>
			{#snippet trigger(hint)}
				<Button
					{...hint}
					id="reader-interface"
					variant="ghost"
					size="icon-sm"
					class="touch-phone:hidden"
					aria-label={m.reader_hide_interface()}
					aria-keyshortcuts={ariaKeys('interface')}
					onclick={() => hideInterface()}
				>
					<Maximize />
				</Button>
			{/snippet}
		</ShortcutTooltip>

		<Sheet.Root bind:open={settingsOpen}>
			<ShortcutTooltip action="profiles" label={m.reader_settings()}>
				{#snippet trigger(hint)}
					<Sheet.Trigger {...hint} disabled={!profile}>
						{#snippet child({ props })}
							<Button
								{...props}
								variant="ghost"
								size="icon-sm"
								aria-label={m.reader_settings()}
								aria-keyshortcuts={ariaKeys('profiles')}
							>
								<Type />
							</Button>
						{/snippet}
					</Sheet.Trigger>
				{/snippet}
			</ShortcutTooltip>
			<Sheet.Content side="right" class="overflow-y-auto">
				<Sheet.Header>
					<Sheet.Title>{m.reader_settings()}</Sheet.Title>
				</Sheet.Header>
				{#if profile}
					<div class="grid gap-6 px-4 pb-6">
						<div class="flex flex-wrap items-center justify-between gap-3 text-sm">
							<span>
								<span class="text-muted-foreground">{m.reader_profile()}:</span>
								<span class="font-medium">{profile.name}</span>
							</span>
							<Button
								variant="outline"
								size="sm"
								onclick={() => {
									settingsOpen = false;
									choosing = true;
								}}
							>
								<SteadyLabel label={m.reader_change_profile()} />
							</Button>
						</div>
						{#key profile.id}
							<ProfileForm {profile} />
						{/key}
					</div>
				{/if}
			</Sheet.Content>
		</Sheet.Root>
	</header>

	<main id="content" class="relative min-h-0 flex-1">
		{#if publication.error || document.error}
			<div class="mx-auto max-w-xl p-4">
				<Alert.Root variant="destructive">
					<Alert.Description>
						{describe(publication.error ?? document.error, instance, {
							404: m.reader_not_readable(),
							422: m.reader_unreadable()
						})}
					</Alert.Description>
				</Alert.Root>
			</div>
		{:else if failure || profiles.error}
			<div class="mx-auto max-w-xl p-4">
				<Alert.Root variant="destructive">
					<Alert.Description>{describe(failure ?? profiles.error, instance)}</Alert.Description>
				</Alert.Root>
			</div>
		{:else if book && profile && typography && readingKnown}
			<Reader
				bind:this={reader}
				{book}
				flow={profile.flow.value}
				wheelPaging={profile.wheel_paging.value}
				columnCount={profile.column_count.value}
				{typography}
				ahead={profile.fetch_ahead.value}
				behind={profile.fetch_behind.value}
				popups={{
					notes: profile.note_popups.value,
					links: profile.link_popups.value,
					externalLinks: profile.external_link_popups.value
				}}
				{annotations}
				marginNotes={!bare}
				annotating={focus !== undefined}
				ribbon={ribbon ?? clothOf(documentId)}
				userId={me.data?.id}
				onselect={selected}
				onannotations={openAnnotations}
				onreach={reachedAnnotation}
				onbookmarks={(shown) => (bookmarksShown = shown)}
				{progress}
				onbookmarkremove={removeBookmarks}
				onadjust={saveAdjusted}
				onadjusting={(dragging) => (draggingEnd = dragging)}
				start={{ ...start, at: Number.isNaN(start.at) ? undefined : start.at }}
				title={m.reader_frame_title({ title })}
				onplace={placed}
				onjump={jumped}
				onmiddle={(touch) => {
					if (focus) {
						unfocus();
					} else if (bare) {
						showInterface();
					} else if (touch) {
						hideInterface(false);
					}
				}}
				onerror={(error) => (failure = error)}
			/>
			{#if bareHint}
				<p
					class="pointer-events-none absolute inset-x-0 bottom-4 mx-auto w-fit max-w-[calc(100%-2rem)] rounded-lg border border-current/15 bg-(--reader-panel) px-4 py-2 text-sm shadow-lg"
					{@attach announced()}
				>
					{hiddenHint()}
				</p>
			{/if}
			{#if focus}
				{#key focus}
					<AnnotationPopup
						{documentId}
						{focus}
						anchor={popupAnchor}
						passage={adjustedHere?.target.exact}
						hidden={draggingEnd}
						onstep={(edge, direction) => reader?.step(edge, direction)}
						userId={me.data?.id}
						shareable={annotationsShareable}
						defaultVisibility={mySettings.data?.default_annotation_visibility ?? 'private'}
						{instance}
						onwrite={() => {
							if (focus?.kind === 'passage') {
								focus = { ...focus, writing: true };
							}
						}}
						onchoose={(annotation) => {
							if (focus) {
								reader?.emphasize(null);
								focus = { kind: 'annotation', anchor: focus.anchor, annotation };
							}
						}}
						onemphasize={(id) => reader?.emphasize(id)}
						onchange={(changed) => (unsaved = changed)}
						onclose={unfocus}
					/>
				{/key}
			{/if}
			{#if adjustFailure || adjustedTooLong}
				<div class="absolute inset-x-0 top-2 mx-auto w-fit max-w-[calc(100%-2rem)]">
					<Alert.Root variant="destructive">
						<Alert.Description>
							{adjustedTooLong
								? m.annotation_passage_too_long_to_save()
								: m.annotation_passage_not_saved({ reason: describe(adjustFailure, instance) })}
						</Alert.Description>
					</Alert.Root>
				</div>
			{/if}
			{#if removed.items.length > 0}
				<div
					data-slot="undo-bar"
					class="absolute inset-x-0 bottom-4 z-20 mx-auto flex w-fit items-center gap-3 rounded-md bg-(--reader-panel) px-4 py-2 text-sm text-(--reader-text) shadow-md"
				>
					<span>{removed.message}</span>
					<Button variant="outline" size="sm" onclick={undoRemoval}>{m.undo()}</Button>
				</div>
			{/if}
			{#if bookmarkFailure}
				<div class="absolute inset-x-0 top-2 mx-auto w-fit max-w-[calc(100%-2rem)]">
					<Alert.Root variant="destructive">
						<Alert.Description>{describe(bookmarkFailure, instance)}</Alert.Description>
					</Alert.Root>
				</div>
			{/if}
			{#if !place || bookOpening.covering}
				<div class="absolute inset-0 grid place-items-center bg-(--bench)">
					<span
						class={[
							'flex items-center gap-2 text-sm text-current/80',
							bookOpening.current && 'opacity-0'
						]}
						{@attach announced()}
					>
						<LoaderCircle class="size-4 animate-spin" aria-hidden="true" />{m.reader_loading()}
					</span>
				</div>
			{/if}
			{#if elsewhere}
				<div
					class="absolute inset-x-0 top-0 flex flex-wrap items-center gap-x-4 gap-y-2 border-b border-current/15 bg-(--reader-panel) px-4 py-2 text-sm shadow-sm"
				>
					<p class="min-w-0 flex-1" {@attach announced()}>
						{tracker?.openedElsewhere
							? m.reading_stopped_at(elsewhere)
							: m.reading_elsewhere(elsewhere)}
					</p>
					<div class="flex gap-2">
						<Button size="sm" onclick={goElsewhere}>
							<SteadyLabel label={m.reading_elsewhere_go()} />
						</Button>
						<Button size="sm" variant="ghost" onclick={() => tracker?.stay()}>
							<SteadyLabel label={m.reading_elsewhere_stay()} />
						</Button>
					</div>
				</div>
			{/if}
			{#if tracker?.finished}
				<div
					class="absolute inset-x-0 bottom-4 mx-auto flex w-fit max-w-[calc(100%-2rem)] flex-wrap items-center gap-x-4 gap-y-2 rounded-lg border border-current/15 bg-(--reader-panel) px-4 py-3 text-sm shadow-lg"
					role="group"
					aria-label={m.reading_finished()}
					onpointerenter={() => clearTimeout(finishedTimer)}
					onpointerleave={() => (finishedTimer = setTimeout(dismissFinished, FINISHED_NOTICE))}
					onfocusin={() => clearTimeout(finishedTimer)}
					onfocusout={() => (finishedTimer = setTimeout(dismissFinished, FINISHED_NOTICE))}
				>
					<span class="flex items-center gap-2 font-medium" {@attach announced()}>
						<Check class="size-4" aria-hidden="true" />{m.reading_finished()}
					</span>
					<span class="flex items-center gap-2">
						{m.reading_finished_rating()}
						<RatingStars
							value={reading.data?.rating}
							onchange={(rating) => {
								tracker?.rate(rating);
								dismissFinished();
							}}
						/>
					</span>
					<Button size="sm" variant="ghost" onclick={() => tracker?.undoFinished()}>
						<SteadyLabel label={m.undo()} />
					</Button>
				</div>
			{/if}
		{:else if !asking}
			<div class="grid h-full place-items-center">
				<span
					class={[
						'flex items-center gap-2 text-sm text-current/80',
						bookOpening.current && 'opacity-0'
					]}
					{@attach announced()}
				>
					<LoaderCircle class="size-4 animate-spin" aria-hidden="true" />{m.reader_loading()}
				</span>
			</div>
		{/if}
		<ProfileChooser
			open={asking && !(publication.error || document.error || failure)}
			profiles={profiles.data?.items ?? []}
			current={profile?.id}
			onchosen={chosen}
			oncancel={profile ? () => (choosing = false) : undefined}
			back={documentPage}
		/>
	</main>

	<footer
		data-slot="reader-bar"
		class="flex h-(--footer-height) shrink-0 items-center gap-2 border-t border-current/15 px-2 max-sm:gap-1 sm:px-4"
		hidden={bare}
	>
		<Button
			variant="ghost"
			size="icon-sm"
			onclick={() => reader?.previous()}
			aria-label={m.reader_previous_page()}
		>
			<ChevronLeft />
		</Button>
		<span class="min-w-0 flex-1 truncate text-sm text-current/80">{heading?.title ?? ''}</span>
		<div
			class="h-1.5 w-24 shrink-0 overflow-hidden rounded-full bg-current/15 max-sm:w-[min(4rem,16vw)] sm:w-48"
			role="progressbar"
			aria-label={m.reader_progress()}
			aria-valuemin={0}
			aria-valuemax={100}
			aria-valuenow={Math.round(progress * 100)}
		>
			<div class="h-full bg-current/60" style:width="{progress * 100}%"></div>
		</div>
		<span class="min-w-10 shrink-0 text-right text-sm text-current/80 tabular-nums">{percent}</span>
		<Button
			variant="ghost"
			size="icon-sm"
			onclick={() => reader?.next()}
			aria-label={m.reader_next_page()}
		>
			<ChevronRight />
		</Button>
	</footer>
</div>
