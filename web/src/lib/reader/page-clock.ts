import { api } from '#lib/api/client.js';
import { queryClient } from '#lib/api/queries.js';
import { pageTimesKey } from './page-times.js';

type Visit = { page: number; started_at: string; seconds: number };

/** How often the time spent on pages goes to the server while the reader stays on one. */
const SEND_EVERY = 60_000;

/** The most visits one request carries, as the server takes them. */
const VISITS_PER_REQUEST = 100;

/**
 * Times the page the reader shows, from the moment it comes on the screen
 * until another one does, the page is hidden or the reader leaves, and
 * sends the whiles to the server, which keeps only those that count as
 * reading.
 */
export class PageClock {
	#documentId: string;
	#page: number | undefined;
	#since: number | undefined;
	#visits: Visit[] = [];
	#timer: ReturnType<typeof setInterval> | undefined;
	#now: () => number;

	constructor(documentId: string, now = () => Date.now()) {
		this.#documentId = documentId;
		this.#now = now;
	}

	/** Takes note of the page on the screen, starting its time. */
	at(page: number) {
		if (page === this.#page && this.#since !== undefined) {
			return;
		}
		this.#stop();
		this.#page = page;
		this.#since = this.#now();
		this.#timer ??= setInterval(() => this.send(false), SEND_EVERY);
	}

	/** Stops the time while the page is hidden; at() or resume() starts it again. */
	pause() {
		this.#stop();
		clearInterval(this.#timer);
		this.#timer = undefined;
	}

	resume() {
		if (this.#page !== undefined) {
			this.at(this.#page);
		}
	}

	/** Sends what was timed so far, even as the page goes away, and goes on timing unless leaving. */
	send(leaving: boolean) {
		const page = this.#page;
		this.#stop();
		if (!leaving && page !== undefined && this.#timer) {
			this.#since = this.#now();
		}
		if (leaving) {
			clearInterval(this.#timer);
			this.#timer = undefined;
		}
		const visits = this.#visits;
		this.#visits = [];
		for (let i = 0; i < visits.length; i += VISITS_PER_REQUEST) {
			api
				.POST('/documents/{document_id}/reading/page-visits', {
					params: { path: { document_id: this.#documentId } },
					body: { visits: visits.slice(i, i + VISITS_PER_REQUEST) },
					keepalive: leaving
				})
				.then(() => queryClient.invalidateQueries({ queryKey: pageTimesKey(this.#documentId) }))
				.catch(() => {
					// A while that fails to send is lost, as a page turned past.
				});
		}
	}

	#stop() {
		if (this.#page !== undefined && this.#since !== undefined) {
			const seconds = Math.round((this.#now() - this.#since) / 1000);
			if (seconds >= 1) {
				this.#visits.push({
					page: this.#page,
					started_at: new Date(this.#since).toISOString(),
					seconds
				});
			}
		}
		this.#since = undefined;
	}
}
