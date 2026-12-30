<!-- @component A passage as the book will show it with these settings. -->
<script lang="ts">
	import { m } from '#lib/paraglide/messages.js';
	import { colorsOf, fontFamilyOf, textSizeOf, type Typography } from './typography.js';

	let { typography }: { typography: Typography } = $props();

	const colors = $derived(colorsOf(typography));
</script>

<p
	data-slot="text-sample"
	class="max-h-48 overflow-hidden rounded-lg border p-4 break-words"
	style:color={colors.text}
	style:background-color={colors.background}
	style:font-family={fontFamilyOf(typography.typeface)}
	style:font-size="{textSizeOf(typography.font_size)}rem"
	style:line-height={typography.line_height}
	style:letter-spacing="{typography.letter_spacing}em"
	style:word-spacing="{typography.word_spacing}em"
	style:text-align={typography.text_align}
	style:hyphens={typography.hyphenation || typography.text_align === 'justify' ? 'auto' : 'manual'}
	style:max-width="calc({typography.line_length}ch + 2rem)"
>
	{m.reader_text_sample()}
</p>
