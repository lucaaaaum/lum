/** A color as a person picks it: its hue in degrees, and how strong and how light it is, in percent. */
export type Hsl = { hue: number; saturation: number; lightness: number };

/** Reads a color written as `#rrggbb`. */
export function hslOf(color: string): Hsl {
	const [red, green, blue] = [1, 3, 5].map((at) => parseInt(color.slice(at, at + 2), 16) / 255);
	const most = Math.max(red, green, blue);
	const least = Math.min(red, green, blue);
	const range = most - least;
	const lightness = (most + least) / 2;
	return {
		hue: range === 0 ? 0 : hueOf(red, green, blue, most, range),
		saturation: range === 0 ? 0 : (100 * range) / (1 - Math.abs(2 * lightness - 1)),
		lightness: 100 * lightness
	};
}

function hueOf(red: number, green: number, blue: number, most: number, range: number): number {
	if (most === red) {
		return (60 * ((green - blue) / range) + 360) % 360;
	}
	return most === green ? 60 * ((blue - red) / range + 2) : 60 * ((red - green) / range + 4);
}

/** Writes a color as `#rrggbb`, by the conversion of CSS Color 4. */
export function hexOf({ hue, saturation, lightness }: Hsl): string {
	const light = lightness / 100;
	const reach = (saturation / 100) * Math.min(light, 1 - light);
	const channel = (n: number) => {
		const k = (n + hue / 30) % 12;
		const value = light - reach * Math.max(-1, Math.min(k - 3, 9 - k, 1));
		return Math.round(255 * value)
			.toString(16)
			.padStart(2, '0');
	};
	return `#${channel(0)}${channel(8)}${channel(4)}`;
}

/** The color a person typed, with or without its `#`, or undefined until it is whole. */
export function typedColor(text: string): string | undefined {
	const digits = /^#?([0-9a-f]{6})$/i.exec(text.trim())?.[1];
	return digits && `#${digits.toLowerCase()}`;
}
