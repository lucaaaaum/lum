import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

const posted = vi.hoisted(() => [] as { body: { visits: unknown[] }; keepalive?: boolean }[]);

vi.mock('#lib/api/client.js', () => ({
	api: {
		POST: (_path: string, options: { body: { visits: unknown[] }; keepalive?: boolean }) => {
			posted.push(options);
			return Promise.resolve({});
		}
	}
}));

vi.mock('#lib/api/queries.js', () => ({ queryClient: { invalidateQueries: () => undefined } }));

import { PageClock } from './page-clock.js';

describe('PageClock', () => {
	let now = 0;
	const clock = () => new PageClock('dom-casmurro', () => now);

	beforeEach(() => {
		now = Date.UTC(1899, 11, 4, 12);
		posted.length = 0;
	});
	afterEach(() => vi.useRealTimers());

	it('times each page from when it comes on the screen until another does', () => {
		const pages = clock();
		pages.at(3);
		now += 40_000;
		pages.at(3);
		now += 20_000;
		pages.at(4);
		now += 30_000;
		pages.send(true);
		expect(posted).toEqual([
			{
				params: { path: { document_id: 'dom-casmurro' } },
				body: {
					visits: [
						{ page: 3, started_at: '1899-12-04T12:00:00.000Z', seconds: 60 },
						{ page: 4, started_at: '1899-12-04T12:01:00.000Z', seconds: 30 }
					]
				},
				keepalive: true
			}
		]);
	});

	it('stops while the reader is hidden, and starts again on the same page', () => {
		const pages = clock();
		pages.at(7);
		now += 10_000;
		pages.pause();
		now += 3_600_000;
		pages.resume();
		now += 5_000;
		pages.send(false);
		expect(posted[0].body.visits).toEqual([
			{ page: 7, started_at: '1899-12-04T12:00:00.000Z', seconds: 10 },
			{ page: 7, started_at: '1899-12-04T13:00:10.000Z', seconds: 5 }
		]);
		expect(posted[0].keepalive).toBe(false);
	});

	it('goes on timing the page after sending, and sends nothing when nothing was timed', () => {
		vi.useFakeTimers();
		const pages = clock();
		pages.send(false);
		expect(posted).toEqual([]);
		pages.at(1);
		now += 61_000;
		vi.advanceTimersByTime(60_000);
		now += 9_000;
		pages.send(true);
		expect(posted.map(({ body }) => body.visits)).toEqual([
			[{ page: 1, started_at: '1899-12-04T12:00:00.000Z', seconds: 61 }],
			[{ page: 1, started_at: '1899-12-04T12:01:01.000Z', seconds: 9 }]
		]);
	});

	it('sends a hundred visits at most at once', () => {
		const pages = clock();
		for (let page = 0; page < 150; page++) {
			pages.at(page);
			now += 6_000;
		}
		pages.send(true);
		expect(posted.map(({ body }) => body.visits.length)).toEqual([100, 50]);
	});
});
