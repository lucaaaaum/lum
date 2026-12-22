<script lang="ts" module>
	import { type Token, type Tokens, lexer } from 'marked';

	const entity = /&(?:#\d+|#x[\da-f]+|[a-z][\da-z]*);/gi;

	// The lexer leaves entities for a browser to read as HTML; here each is
	// read alone, so nothing around it is ever parsed as markup.
	function plain(text: string): string {
		return text.replace(
			entity,
			(found) => new DOMParser().parseFromString(found, 'text/html').body.textContent ?? found
		);
	}

	function safe(href: string): string | undefined {
		return /^(https?:\/\/|mailto:)/i.test(href) ? href : undefined;
	}
</script>

<script lang="ts">
	let { source }: { source: string } = $props();

	// A line break in a note is one the user typed, as in GitHub's comments.
	const tokens = $derived(lexer(source, { gfm: true, breaks: true }));
</script>

<!-- Every token becomes an element of ours and its text stays text: no HTML in
a note, which another user may have written, is ever handed to the browser. -->
{#snippet render(tokens: Token[] | undefined)}
	{#each tokens ?? [] as token, i (i)}
		{#if token.type === 'paragraph'}
			<p>{@render render(token.tokens)}</p>
		{:else if token.type === 'text'}
			{#if token.tokens}{@render render(token.tokens)}{:else}{plain(token.text)}{/if}
		{:else if token.type === 'strong'}
			<strong>{@render render(token.tokens)}</strong>
		{:else if token.type === 'em'}
			<em>{@render render(token.tokens)}</em>
		{:else if token.type === 'del'}
			<del>{@render render(token.tokens)}</del>
		{:else if token.type === 'br'}
			<br />
		{:else if token.type === 'codespan'}
			<code>{token.text}</code>
		{:else if token.type === 'code'}
			<pre><code>{token.text}</code></pre>
		{:else if token.type === 'heading'}
			<p class="heading">{@render render(token.tokens)}</p>
		{:else if token.type === 'blockquote'}
			<blockquote>{@render render(token.tokens)}</blockquote>
		{:else if token.type === 'hr'}
			<hr />
		{:else if token.type === 'list'}
			{@const list = token as Tokens.List}
			<svelte:element
				this={list.ordered ? 'ol' : 'ul'}
				start={list.ordered ? list.start || 1 : undefined}
			>
				{#each list.items as item, i (i)}
					<li class={[item.task && 'task']}>{@render render(item.tokens)}</li>
				{/each}
			</svelte:element>
		{:else if token.type === 'checkbox'}
			<input type="checkbox" checked={(token as Tokens.Checkbox).checked} disabled />
		{:else if token.type === 'table'}
			{@const table = token as Tokens.Table}
			<table>
				<thead>
					<tr>
						{#each table.header as cell, i (i)}
							<th style:text-align={cell.align}>{@render render(cell.tokens)}</th>
						{/each}
					</tr>
				</thead>
				<tbody>
					{#each table.rows as row, i (i)}
						<tr>
							{#each row as cell, i (i)}
								<td style:text-align={cell.align}>{@render render(cell.tokens)}</td>
							{/each}
						</tr>
					{/each}
				</tbody>
			</table>
		{:else if token.type === 'link' || token.type === 'image'}
			<!-- An image is only linked: loading it would tell its site who reads the note. -->
			{@const href = safe(token.href)}
			{#if href}
				<!-- eslint-disable-next-line svelte/no-navigation-without-resolve -->
				<a {href} target="_blank" rel="noopener noreferrer nofollow">
					{#if token.type === 'image'}{plain(token.text) || href}{:else}{@render render(
							token.tokens
						)}{/if}
				</a>
			{:else}
				{plain(token.text)}
			{/if}
		{:else if token.type === 'escape'}
			{token.text}
		{:else if token.type !== 'space' && token.type !== 'def'}
			{token.raw}
		{/if}
	{/each}
{/snippet}

<div class="markdown break-words">{@render render(tokens)}</div>

<style>
	.markdown > :global(* + *),
	.markdown :global(blockquote > * + *) {
		margin-top: 0.5em;
	}

	.markdown :global(.heading) {
		font-weight: 600;
	}

	.markdown :global(a) {
		text-decoration: underline;
		text-underline-offset: 2px;
	}

	.markdown :global(ul) {
		list-style: disc;
		padding-inline-start: 1.25em;
	}

	.markdown :global(ol) {
		list-style: decimal;
		padding-inline-start: 1.5em;
	}

	.markdown :global(li.task) {
		list-style: none;
		margin-inline-start: -1.25em;
	}

	.markdown :global(blockquote) {
		border-inline-start: 2px solid currentColor;
		padding-inline-start: 0.6em;
		opacity: 0.8;
	}

	.markdown :global(code) {
		font-family: ui-monospace, monospace;
		font-size: 0.9em;
	}

	.markdown :global(pre) {
		overflow-x: auto;
	}

	.markdown :global(table) {
		display: block;
		overflow-x: auto;
	}

	.markdown :global(:is(th, td)) {
		border: 1px solid color-mix(in srgb, currentColor 25%, transparent);
		padding: 0.15em 0.4em;
	}
</style>
