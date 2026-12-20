/**
 * Text with emphasis and links, as a tree rather than markup, so text that comes from
 * a book, and later from the forum and annotations, is shown as text and
 * never parsed as HTML.
 */
export type RichNode = string | { tag: string; children: RichNode[]; link?: unknown };

export type RichParagraph = RichNode[];

const emphasis = new Set(['em', 'strong', 'sup', 'sub']);

/** The tag a node is drawn with, or none when it is not one rich text allows. */
export function tagOf(node: { tag: string }): string | undefined {
	return emphasis.has(node.tag) ? node.tag : undefined;
}

/** Keeps only what is rich text, whatever was posted. */
export function richParagraphs(value: unknown): RichParagraph[] {
	return Array.isArray(value) ? value.filter(Array.isArray).map(richNodes) : [];
}

function richNodes(nodes: unknown[]): RichNode[] {
	return nodes.flatMap((node): RichNode[] => {
		if (typeof node === 'string') {
			return [node];
		}
		if (node && typeof node === 'object' && 'tag' in node && 'children' in node) {
			const { tag, children, link } = node as { tag: unknown; children: unknown; link?: unknown };
			if (typeof tag === 'string' && Array.isArray(children)) {
				return [{ tag, children: richNodes(children), link }];
			}
		}
		return [];
	});
}
