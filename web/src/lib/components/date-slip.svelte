<!-- @component The days the user started and finished a book, stamped on a slip as a library stamped the ones it lent (DESIGN.md R94, R113). -->
<script lang="ts">
	import { tick } from 'svelte';
	import { createMutation, createQuery, keepPreviousData } from '@tanstack/svelte-query';
	import { describe } from '#lib/api/errors.js';
	import { readThroughsPageSize, readThroughsQuery } from '#lib/api/queries.js';
	import { announce } from '#lib/announcer.svelte.js';
	import Pagination from '#lib/components/pagination.svelte';
	import * as Alert from '#lib/components/ui/alert/index.js';
	import { formatDay, stampOf, today } from '#lib/days.js';
	import { m } from '#lib/paraglide/messages.js';
	import { type ReadThrough, type ReadThroughEnd, correctReadThrough } from '#lib/readings.js';

	let { documentId, instance }: { documentId: string; instance: string } = $props();

	const fewestRows = 3;
	const ends: ReadThroughEnd[] = ['started_on', 'finished_on'];

	let page = $state(0);
	const readThroughs = createQuery(() => ({
		...readThroughsQuery(documentId, page),
		placeholderData: keepPreviousData
	}));
	const rows = $derived((readThroughs.data?.items ?? []).toReversed());
	const blanks = $derived(Math.max(0, fewestRows - rows.length));
	const pages = $derived(Math.ceil((readThroughs.data?.total_count ?? 0) / readThroughsPageSize));

	let table: HTMLTableElement;
	let editing = $state<string>();
	let refused = $state(false);
	let fresh = $state<string>();
	let known: Set<string> | undefined;
	let followed = false;

	/** Brings the next stamp into view, for a user who has just pressed what makes it. */
	export function follow() {
		followed = true;
	}

	$effect(() => {
		if (!readThroughs.data || readThroughs.isPlaceholderData) {
			return;
		}
		const stamped = rows.flatMap((row) =>
			ends.filter((end) => row[end]).map((end) => ({ key: keyOf(row, end), end, day: row[end]! }))
		);
		const added = page === 0 && known && stamped.findLast(({ key }) => !known!.has(key));
		known = new Set(stamped.map(({ key }) => key));
		if (added && added.day === today()) {
			fresh = added.key;
			announce(labelOf(added.end, added.day));
			if (followed) {
				tick().then(() =>
					table.querySelector('[data-fresh]')?.scrollIntoView({ block: 'nearest' })
				);
			}
		} else if (fresh && !known.has(fresh)) {
			fresh = undefined;
		}
		followed = false;
	});

	function keyOf(row: ReadThrough, end: ReadThroughEnd): string {
		return `${row.id} ${end}`;
	}

	function labelOf(end: ReadThroughEnd, day: string): string {
		const date = formatDay(day);
		return end === 'started_on' ? m.started_on({ date }) : m.finished_on({ date });
	}

	/** No two stamps fall alike, but each always falls the same way. */
	function fallOf(key: string): string {
		const seed = [...key].reduce((sum, letter) => (sum * 31 + letter.charCodeAt(0)) % 9973, 7);
		const turn = (seed % 15) / 2 - 3.5;
		return `rotate(${turn}deg) translate(${(seed % 7) - 3}px, ${(seed % 4) - 1}px)`;
	}

	const correction = createMutation(() => ({
		mutationFn: ({ row, end, day }: { row: ReadThrough; end: ReadThroughEnd; day: string }) =>
			correctReadThrough(documentId, row, end, day)
	}));

	function edit(key: string) {
		refused = false;
		correction.reset();
		fresh = undefined;
		editing = key;
	}

	function save(row: ReadThrough, end: ReadThroughEnd, input: HTMLInputElement) {
		if (editing !== keyOf(row, end)) {
			return;
		}
		if (!input.validity.valid) {
			refused = true;
			return;
		}
		refused = false;
		editing = undefined;
		if (input.value !== (row[end] ?? '')) {
			known?.add(keyOf(row, end));
			correction.mutate({ row, end, day: input.value });
		}
	}

	async function pressed(event: KeyboardEvent, row: ReadThrough, end: ReadThroughEnd) {
		if (event.key !== 'Enter' && event.key !== 'Escape') {
			return;
		}
		event.preventDefault();
		event.stopPropagation();
		const cell = (event.currentTarget as HTMLElement).closest('td');
		if (event.key === 'Enter') {
			save(row, end, event.currentTarget as HTMLInputElement);
		} else {
			refused = false;
			editing = undefined;
		}
		await tick();
		cell?.querySelector('button')?.focus();
	}
</script>

<div class="grid content-start gap-3">
	<div data-slot="date-slip">
		<table bind:this={table} class="w-full table-fixed border-collapse">
			<caption class="sr-only">{m.reading_dates()}</caption>
			<thead>
				<tr>
					<th scope="col">{m.reading_started()}</th>
					<th scope="col">{m.reading_finished_on()}</th>
				</tr>
			</thead>
			<tbody>
				{#each rows as row (row.id)}
					<tr>
						{#each ends as end (end)}
							{@const key = keyOf(row, end)}
							{@const day = row[end]}
							<td data-fresh={fresh === key ? '' : undefined}>
								{#if editing === key}
									<!-- svelte-ignore a11y_autofocus: the user asked to change this very date -->
									<input
										type="date"
										autofocus
										value={day ?? ''}
										min={end === 'finished_on' ? row.started_on : undefined}
										max={(end === 'started_on' && row.finished_on) || today()}
										aria-label={end === 'started_on'
											? m.reading_started()
											: m.reading_finished_on()}
										aria-invalid={refused}
										onkeydown={(event) => pressed(event, row, end)}
										onblur={(event) => save(row, end, event.currentTarget)}
									/>
								{:else if day}
									<button type="button" data-slot="date-stamp" onclick={() => edit(key)}>
										<span class="sr-only">{m.change_date({ date: labelOf(end, day) })}</span>
										<span data-slot="date-ink" aria-hidden="true" style:--fall={fallOf(key)}>
											{stampOf(day)}
										</span>
									</button>
									{#if fresh === key}
										<span data-slot="stamp-shade" aria-hidden="true"></span>
										<span data-slot="stamp" aria-hidden="true"><i></i><i></i><i></i></span>
									{/if}
								{:else if end === 'started_on'}
									<button
										type="button"
										data-slot="date-stamp"
										aria-label={m.add_start_date()}
										onclick={() => edit(key)}
									>
										<span aria-hidden="true">+</span>
									</button>
								{/if}
							</td>
						{/each}
					</tr>
				{/each}
				{#each { length: blanks } as _, index (index)}
					<tr aria-hidden="true"><td></td><td></td></tr>
				{/each}
			</tbody>
		</table>
	</div>
	<Pagination bind:page {pages} />
	{#if refused || correction.error}
		<Alert.Root variant="destructive">
			<Alert.Description>
				{refused
					? m.reading_dates_refused()
					: describe(correction.error, instance, { 422: m.reading_dates_refused() })}
			</Alert.Description>
		</Alert.Root>
	{/if}
</div>
