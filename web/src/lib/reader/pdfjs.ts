/**
 * PDF.js, which the reader's frame draws PDF pages with. The frame has an
 * opaque origin and may load nothing by URL, so the interface hands it the
 * library and the files it asks for as blobs and bytes.
 */

/**
 * The library and its worker, which the frame runs in its own thread: the
 * build with what older browsers lack, since Samsung Internet and the
 * browsers of older phones run on engines many versions behind.
 */
export async function pdfjsScripts(): Promise<{ library: Blob; worker: Blob }> {
	const [library, worker] = await Promise.all([
		import('pdfjs-dist/legacy/build/pdf.min.mjs?raw'),
		import('pdfjs-dist/legacy/build/pdf.worker.min.mjs?raw')
	]);
	const script = (source: string) => new Blob([source], { type: 'text/javascript' });
	return { library: script(library.default), worker: script(worker.default) };
}

// The decoders of scanned pages' images (JBIG2, JPEG 2000), the fonts a PDF
// names without embedding, and the CMaps of East Asian text, as assets of
// the interface, fetched only when a page needs one.
const files = import.meta.glob<string>(
	[
		'/node_modules/pdfjs-dist/wasm/*.wasm',
		'/node_modules/pdfjs-dist/standard_fonts/*.{pfb,ttf}',
		'/node_modules/pdfjs-dist/cmaps/*.bcmap'
	],
	{ query: '?url', import: 'default' }
);

const directories: Record<string, string> = {
	wasmUrl: 'wasm',
	standardFontDataUrl: 'standard_fonts',
	cMapUrl: 'cmaps'
};

/** A file PDF.js asks for by its kind and name, or undefined when it has none. */
export async function pdfjsFile(kind: string, filename: string): Promise<Uint8Array | undefined> {
	const load = files[`/node_modules/pdfjs-dist/${directories[kind]}/${filename}`];
	if (!load) {
		return undefined;
	}
	const response = await fetch(await load());
	return response.ok ? new Uint8Array(await response.arrayBuffer()) : undefined;
}
