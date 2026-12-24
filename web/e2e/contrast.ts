import type { Page } from '@playwright/test';

/**
 * The contrast of what marks each form control on screen (its border, or its
 * fill where it has none) against what lies behind it, which WCAG 1.4.11
 * asks to be at least 3:1, with the control it belongs to.
 */
export async function controlBoundaries(page: Page) {
	return page.evaluate(() => {
		const context = document
			.createElement('canvas')
			.getContext('2d', { willReadFrequently: true })!;
		type Rgba = [number, number, number, number];
		const rgba = (color: string): Rgba => {
			context.clearRect(0, 0, 1, 1);
			context.fillStyle = '#000';
			context.fillStyle = color;
			context.fillRect(0, 0, 1, 1);
			const [r, g, b, a] = context.getImageData(0, 0, 1, 1).data;
			return [r, g, b, a / 255];
		};
		const over = ([r, g, b, a]: Rgba, [br, bg, bb]: Rgba): Rgba => [
			r * a + br * (1 - a),
			g * a + bg * (1 - a),
			b * a + bb * (1 - a),
			1
		];
		const behind = (element: Element | null): Rgba => {
			const layers: Rgba[] = [];
			for (let node = element; node; node = node.parentElement) {
				const color = rgba(getComputedStyle(node).backgroundColor);
				if (color[3] > 0) {
					layers.push(color);
					if (color[3] === 1) {
						break;
					}
				}
			}
			return layers.reduceRight<Rgba>((base, layer) => over(layer, base), [255, 255, 255, 1]);
		};
		const luminance = ([r, g, b]: Rgba) => {
			const [lr, lg, lb] = [r, g, b].map((channel) => {
				const c = channel / 255;
				return c <= 0.04045 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4;
			});
			return 0.2126 * lr + 0.7152 * lg + 0.0722 * lb;
		};
		const contrast = (a: Rgba, b: Rgba) => {
			const [light, dark] = [luminance(a), luminance(b)].sort((x, y) => y - x);
			return (light + 0.05) / (dark + 0.05);
		};

		return [
			...document.querySelectorAll<HTMLElement>(
				'input:not([type="hidden"], [type="color"], [type="range"]), textarea, select, [role="radio"], [role="switch"], [role="checkbox"], [role="combobox"]'
			)
		]
			.filter(
				(element) =>
					element.checkVisibility() &&
					!element.matches(':disabled, [aria-disabled="true"], [data-disabled]')
			)
			.map((element) => {
				const style = getComputedStyle(element);
				const background = behind(element.parentElement);
				// A control with neither border nor fill, such as half of a rating
				// star, is drawn by its content, in its text color.
				const bordered = parseFloat(style.borderTopWidth) >= 1 && rgba(style.borderTopColor)[3] > 0;
				const filled = rgba(style.backgroundColor)[3] > 0;
				const mark = over(
					rgba(bordered ? style.borderTopColor : filled ? style.backgroundColor : style.color),
					background
				);
				return {
					control: element.outerHTML.slice(0, 100),
					contrast: Math.round(contrast(mark, background) * 100) / 100
				};
			});
	});
}

/** The contrast of the focused element's outline against the page behind it. */
export async function focusOutline(page: Page) {
	return page.evaluate(() => {
		const element = document.activeElement;
		if (!element || element === document.body) {
			return null;
		}
		const context = document
			.createElement('canvas')
			.getContext('2d', { willReadFrequently: true })!;
		const rgb = (color: string) => {
			context.clearRect(0, 0, 1, 1);
			context.fillStyle = '#fff';
			context.fillRect(0, 0, 1, 1);
			context.fillStyle = color;
			context.fillRect(0, 0, 1, 1);
			return [...context.getImageData(0, 0, 1, 1).data.slice(0, 3)];
		};
		let background = 'rgb(255, 255, 255)';
		for (let node = element.parentElement; node; node = node.parentElement) {
			const color = getComputedStyle(node).backgroundColor;
			if (color !== 'rgba(0, 0, 0, 0)' && color !== 'transparent') {
				background = color;
				break;
			}
		}
		const luminance = (channels: number[]) => {
			const [r, g, b] = channels.map((channel) => {
				const c = channel / 255;
				return c <= 0.04045 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4;
			});
			return 0.2126 * r + 0.7152 * g + 0.0722 * b;
		};
		const [light, dark] = [
			luminance(rgb(getComputedStyle(element).outlineColor)),
			luminance(rgb(background))
		].sort((a, b) => b - a);
		return {
			element: element.outerHTML.slice(0, 100),
			contrast: Math.round(((light + 0.05) / (dark + 0.05)) * 100) / 100
		};
	});
}

/**
 * The contrast of each pair of CSS variables as an element sees them (the
 * root unless `within` names another), against the minimum WCAG asks of it.
 */
export async function contrastOf(page: Page, pairs: [string, string, number][], within = ':root') {
	return page.evaluate(
		({ pairs, within }) => {
			const element = document.querySelector(within)!;
			const style = getComputedStyle(element);
			const context = document.createElement('canvas').getContext('2d', {
				willReadFrequently: true
			})!;
			const rgb = (color: string, under = [255, 255, 255]) => {
				context.clearRect(0, 0, 1, 1);
				context.fillStyle = `rgb(${under.join(' ')})`;
				context.fillRect(0, 0, 1, 1);
				context.fillStyle = color;
				context.fillRect(0, 0, 1, 1);
				return [...context.getImageData(0, 0, 1, 1).data.slice(0, 3)];
			};
			const luminance = (channels: number[]) => {
				const [r, g, b] = channels.map((channel) => {
					const c = channel / 255;
					return c <= 0.04045 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4;
				});
				return 0.2126 * r + 0.7152 * g + 0.0722 * b;
			};
			return pairs.map(([front, back, minimum]) => {
				const behind = rgb(style.getPropertyValue(back).trim());
				const ahead = rgb(style.getPropertyValue(front).trim(), behind);
				const [light, dark] = [luminance(ahead), luminance(behind)].sort((a, b) => b - a);
				return {
					pair: `${front} on ${back}`,
					contrast: Math.round(((light + 0.05) / (dark + 0.05)) * 100) / 100,
					minimum
				};
			});
		},
		{ pairs, within }
	);
}
