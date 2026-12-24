/**
 * The book cloths a cover drawn by lum is bound in, deep enough that light
 * lettering reads on each of them, in light and dark alike (DESIGN.md R42).
 */
export const cloths = [
	'#7a2e2a',
	'#2f4a3a',
	'#8a5f1f',
	'#2c3e5c',
	'#5b3a5e',
	'#84462a',
	'#3d5560',
	'#56561f'
] as const;

/** The cloth of a document's drawn cover, always the same for the same document. */
export function clothOf(key: string): (typeof cloths)[number] {
	let hash = 0;
	for (const character of key) {
		hash = (hash * 31 + character.codePointAt(0)!) >>> 0;
	}
	return cloths[hash % cloths.length];
}

/**
 * The color of a cover's pixels (RGBA, as a canvas gives them), each weighed
 * by how colorful it is, so the cover's color shows rather than the gray its
 * whites and blacks would average to; a gray cover stays gray.
 */
export function colorOfPixels(pixels: ArrayLike<number>): string | undefined {
	let [red, green, blue, weight] = [0, 0, 0, 0];
	let [plainRed, plainGreen, plainBlue, count] = [0, 0, 0, 0];
	for (let at = 0; at + 3 < pixels.length; at += 4) {
		if (pixels[at + 3] < 128) {
			continue;
		}
		const [r, g, b] = [pixels[at], pixels[at + 1], pixels[at + 2]];
		const chroma = (Math.max(r, g, b) - Math.min(r, g, b)) / 255;
		red += r * chroma;
		green += g * chroma;
		blue += b * chroma;
		weight += chroma;
		plainRed += r;
		plainGreen += g;
		plainBlue += b;
		count++;
	}
	if (count === 0) {
		return undefined;
	}
	const [r, g, b] =
		weight > count * 0.05
			? [red / weight, green / weight, blue / weight]
			: [plainRed / count, plainGreen / count, plainBlue / count];
	return hexOf(r, g, b);
}

/**
 * The cover's color made deep enough to stand out on a light page, as a
 * ribbon dyed in it would, keeping its hue.
 */
export function ribbonOf(color: string): string {
	let [r, g, b] = [1, 3, 5].map((at) => parseInt(color.slice(at, at + 2), 16));
	for (let step = 0; step < 12 && luminanceOf(r, g, b) > 0.12; step++) {
		[r, g, b] = [r * 0.85, g * 0.85, b * 0.85];
	}
	return hexOf(r, g, b);
}

/** The color of a ribbon for a cover image, or undefined when the browser cannot read it. */
export async function ribbonOfCover(image: Blob): Promise<string | undefined> {
	try {
		const bitmap = await createImageBitmap(image, { resizeWidth: 16, resizeHeight: 24 });
		const canvas = new OffscreenCanvas(16, 24);
		const context = canvas.getContext('2d');
		context?.drawImage(bitmap, 0, 0);
		bitmap.close();
		const color = context && colorOfPixels(context.getImageData(0, 0, 16, 24).data);
		return color ? ribbonOf(color) : undefined;
	} catch {
		return undefined;
	}
}

function hexOf(...channels: number[]): string {
	return `#${channels.map((channel) => Math.round(channel).toString(16).padStart(2, '0')).join('')}`;
}

function luminanceOf(...channels: number[]): number {
	const [red, green, blue] = channels.map((value) => {
		const channel = value / 255;
		return channel <= 0.04045 ? channel / 12.92 : ((channel + 0.055) / 1.055) ** 2.4;
	});
	return 0.2126 * red + 0.7152 * green + 0.0722 * blue;
}
