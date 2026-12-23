import type { Typeface } from './typography.js';
import atkinsonRanges from '@fontsource/atkinson-hyperlegible/unicode.json';
import literataRanges from '@fontsource-variable/literata/unicode.json';

/** A font file of a typeface, as FontFace takes it. */
export type Face = { family: string; bytes: ArrayBuffer; descriptors: FontFaceDescriptors };

type Files = Record<string, string>;
type Ranges = Record<string, string>;

const literata = import.meta.glob<string>(
	'/node_modules/@fontsource-variable/literata/files/*-wght-*.woff2',
	{ query: '?url', import: 'default', eager: true }
);
const atkinson = import.meta.glob<string>(
	'/node_modules/@fontsource/atkinson-hyperlegible/files/*.woff2',
	{ query: '?url', import: 'default', eager: true }
);
const openDyslexic = import.meta.glob<string>(
	'/node_modules/@fontsource/opendyslexic/files/*.woff2',
	{ query: '?url', import: 'default', eager: true }
);

const bundled: Partial<Record<Typeface, () => Promise<Face[]>>> = {
	literata: () => faces('Literata', literata, literataRanges),
	atkinson_hyperlegible: () => faces('Atkinson Hyperlegible', atkinson, atkinsonRanges),
	open_dyslexic: () => faces('OpenDyslexic', openDyslexic, {})
};

const loading = new Map<Typeface, Promise<Face[]>>();

/**
 * Loads a typeface lum brings into the page and gives its files, for the
 * reader's frame, which can fetch nothing; the others have none.
 */
export function loadTypeface(typeface: Typeface): Promise<Face[]> {
	const load = bundled[typeface];
	if (!load) {
		return Promise.resolve([]);
	}
	let loaded = loading.get(typeface);
	if (!loaded) {
		loaded = load();
		loading.set(typeface, loaded);
		loaded.catch(() => loading.delete(typeface));
	}
	return loaded;
}

async function faces(family: string, files: Files, ranges: Ranges): Promise<Face[]> {
	const faces = await Promise.all(
		Object.entries(files).map(async ([path, url]) => {
			const response = await fetch(url);
			if (!response.ok) {
				throw new Error(`${path}: ${response.status}`);
			}
			const bytes = await response.arrayBuffer();
			return { family, bytes, descriptors: descriptorsOf(path, ranges) };
		})
	);
	await Promise.all(
		faces.map(async ({ family, bytes, descriptors }) =>
			document.fonts.add(await new FontFace(family, bytes, descriptors).load())
		)
	);
	return faces;
}

// Fontsource names each file <typeface>-<subset>-<weight>-<style>.woff2, with
// "wght" for a variable weight.
function descriptorsOf(path: string, ranges: Ranges): FontFaceDescriptors {
	const [, weight, style] = /-(wght|\d+)-(normal|italic)\.woff2$/.exec(path) ?? [];
	const subset = Object.keys(ranges)
		.sort((a, b) => b.length - a.length)
		.find((name) => path.includes(`-${name}-${weight}-`));
	return {
		weight: weight === 'wght' ? '200 900' : weight,
		style,
		...(subset && { unicodeRange: ranges[subset] })
	};
}
