import { api, bodyOf } from '#lib/api/client.js';
import { today } from '#lib/days.js';
import { queryClient, readingQuery } from '#lib/api/queries.js';
import {
	type Position,
	type Reading,
	type ReadingStatus,
	showSaved,
	updateReading
} from '#lib/readings.js';

/** How long the reader rests on a place before saving it, so turning pages saves once. */
const SAVE_DELAY = 2000;

/** A place another device saved that differs from this one by less is the same place. */
const SAME_PLACE = 0.01;

/**
 * Keeps the server told where the user is in a book, as the reader reports
 * it, and notices when another device read elsewhere since.
 */
export class ReadingProgress {
	/** A reading another device saved since, at another place; saving waits until the user answers. */
	elsewhere = $state<Reading | undefined>();
	/** Whether elsewhere is only where the user had stopped before opening the book at another place. */
	openedElsewhere = $state(false);
	/** Set when reaching the end marked the book as read, with the status it had before. */
	finished = $state<{ previous?: ReadingStatus } | undefined>();

	#documentId: string;
	#lastKnown: string | undefined;
	#status: ReadingStatus | undefined;
	#pending: Position | undefined;
	#timer: ReturnType<typeof setTimeout> | undefined;
	#placeWhenAsked: { unitId: string; at: number } | undefined;
	// After the user undid "read", the end of the book no longer marks it as
	// read until they leave the end.
	#finishUndone = false;

	constructor(documentId: string, saved: Reading | undefined) {
		this.#documentId = documentId;
		this.#lastKnown = saved?.last_read_at;
		this.#status = saved?.status;
	}

	/** Takes note of the place the reader shows, saving it once the reader rests there. */
	placed(position: Position) {
		if (this.elsewhere) {
			const asked = this.#placeWhenAsked;
			if (asked && asked.unitId === position.unit_id && asked.at === position.progression) {
				return;
			}
			this.#settled();
		}
		if (position.total_progression < 1) {
			this.#finishUndone = false;
		} else if (this.#finishUndone) {
			position = { ...position, total_progression: 0.999 };
		}
		this.#pending = position;
		clearTimeout(this.#timer);
		this.#timer = setTimeout(() => this.#save(false), SAVE_DELAY);
	}

	/** Saves the place now, even as the page goes away. */
	flush() {
		clearTimeout(this.#timer);
		this.#save(true);
	}

	async #save(leaving: boolean) {
		const body = this.#pending;
		this.#pending = undefined;
		if (!body) {
			return;
		}
		try {
			const saved = await bodyOf(
				api.PUT('/documents/{document_id}/reading/position', {
					params: { path: { document_id: this.#documentId } },
					body: { ...body, today: today() },
					keepalive: leaving
				})
			);
			this.#lastKnown = saved.last_read_at;
			if (saved.status === 'read' && this.#status !== 'read') {
				this.finished = { previous: this.#status };
			}
			this.#status = saved.status;
			showSaved(this.#documentId, saved);
		} catch {
			// A place that fails to save is saved with the next one.
		}
	}

	/**
	 * Asks the server where the user stopped, and offers that place when
	 * another device saved it since, or when the page opened elsewhere than
	 * the server's place. A place on any of the pages shown together is no
	 * other place.
	 */
	async compare(current: Position, pagesShown: string[], sinceOpened: boolean) {
		const saved = await queryClient
			.fetchQuery({ ...readingQuery(this.#documentId), staleTime: 0 })
			.catch(() => undefined);
		const position = saved?.position;
		if (!saved || !position || (sinceOpened && saved.last_read_at === this.#lastKnown)) {
			return;
		}
		this.#status = saved.status;
		const same =
			pagesShown.includes(position.unit_id) ||
			(position.unit_id === current.unit_id &&
				Math.abs(position.total_progression - current.total_progression) < SAME_PLACE);
		if (same) {
			this.#lastKnown = saved.last_read_at;
			return;
		}
		clearTimeout(this.#timer);
		this.#pending = undefined;
		this.#placeWhenAsked = { unitId: current.unit_id, at: current.progression };
		this.openedElsewhere = !sinceOpened;
		this.elsewhere = saved;
	}

	/** The user chose to stay: the other place is forgotten, and saving resumes as they read. */
	stay() {
		this.#settled();
	}

	#settled() {
		this.#lastKnown = this.elsewhere?.last_read_at ?? this.#lastKnown;
		this.elsewhere = undefined;
		this.#placeWhenAsked = undefined;
	}

	async rate(rating: number) {
		const saved = await updateReading(this.#documentId, { rating });
		this.#status = saved.status;
	}

	/** Takes back the "read" reaching the end set, returning to the status before it. */
	async undoFinished() {
		const previous = this.finished?.previous;
		this.finished = undefined;
		this.#finishUndone = true;
		const saved = await updateReading(
			this.#documentId,
			previous ? { undo: true, status: previous } : { undo: true, clear: ['status'] }
		);
		this.#status = saved.status;
	}
}
