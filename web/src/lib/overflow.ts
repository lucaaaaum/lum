import type { Attachment } from 'svelte/attachments';

/**
 * Reports whether an element cuts its text off, now and whenever its size or
 * the page's typefaces change: one that loads late fills the same box with
 * more or fewer lines, which no resize tells.
 */
export function watchCut(report: (cut: boolean) => void): Attachment<HTMLElement> {
	return (element) => {
		const measure = () => report(cutsText(element));
		const observer = new ResizeObserver(measure);
		observer.observe(element);
		document.fonts.addEventListener('loadingdone', measure);
		return () => {
			observer.disconnect();
			document.fonts.removeEventListener('loadingdone', measure);
		};
	};
}

/** Half a line of slack, since a handwritten font's strokes reach past the line they are on. */
function cutsText(element: HTMLElement): boolean {
	const line = parseFloat(getComputedStyle(element).lineHeight) || 0;
	return element.scrollHeight - element.clientHeight > line / 2;
}
