<script lang="ts" module>
	import type { components } from '#lib/api/schema.js';

	export type Accessibility = components['schemas']['AccessibilityDto'];
</script>

<script lang="ts">
	import { Accessibility as AccessibilityIcon } from '@lucide/svelte';
	import { Button } from '#lib/components/ui/button/index.js';
	import SteadyLabel from '#lib/components/steady-label.svelte';
	import * as Dialog from '#lib/components/ui/dialog/index.js';
	import { m } from '#lib/paraglide/messages.js';

	// What an edition says of its accessibility, in the order and words of
	// the W3C's Accessibility Metadata Display Guide 2.1: ways of reading,
	// conformance, navigation, rich content, hazards, the publisher's
	// summary, then everything else. A part the edition says nothing of is
	// left out, but for the ways of reading and the conformance, which say
	// that nothing is known rather than that the book is inaccessible.
	let { accessibility }: { accessibility?: Accessibility } = $props();

	const features = $derived(new Set(accessibility?.features ?? []));
	const hazards = $derived(new Set(accessibility?.hazards ?? []));
	const sufficient = $derived(accessibility?.access_modes_sufficient ?? []);
	const only = (mode: string) => sufficient.some((set) => set?.length === 1 && set[0] === mode);
	const has = (...names: string[]) => names.some((name) => features.has(name));
	const lines = (...each: (string | false)[]): string[] =>
		each.filter((line): line is string => line !== false);

	const waysOfReading = $derived.by(() => {
		const ways = lines(
			has('displayTransformability') ? m.a11y_appearance_modifiable() : m.a11y_appearance_unknown(),
			only('textual')
				? m.a11y_nonvisual_readable()
				: sufficient.length > 0 || (accessibility?.access_modes ?? []).length > 0
					? m.a11y_nonvisual_not_fully()
					: m.a11y_nonvisual_unknown()
		);
		if (has('alternativeText')) {
			ways.push(m.a11y_alternative_text());
		}
		if (has('synchronizedAudioText')) {
			ways.push(m.a11y_audio_synchronized());
		} else if (only('auditory')) {
			ways.push(m.a11y_audio_only());
		}
		return ways;
	});

	// EPUB Accessibility names the WCAG level in its claim, as text since 1.1
	// and as the end of an address in 1.0.
	const level = $derived.by(() => {
		for (const claim of accessibility?.conforms_to ?? []) {
			const named =
				/WCAG\s*2\.\d\s*Level\s*(A{1,3})\b/i.exec(claim) ?? /#wcag-(a{1,3})$/i.exec(claim);
			if (named) {
				return named[1].toUpperCase();
			}
		}
		return undefined;
	});

	const conformance = $derived.by(() => {
		const claims = accessibility?.conforms_to ?? [];
		const verdict =
			level === 'AA' || level === 'AAA'
				? m.a11y_conformance_accepted()
				: level === 'A'
					? m.a11y_conformance_minimum()
					: claims.length > 0
						? m.a11y_conformance_claimed()
						: m.a11y_conformance_unknown();
		const certifier = accessibility?.certified_by
			? lines(
					m.a11y_certified_by({ who: accessibility.certified_by }),
					accessibility.certifier_credential ?? false
				)
			: [];
		return [verdict, ...claims, ...certifier];
	});

	const navigation = $derived(
		lines(
			has('tableOfContents') && m.a11y_navigation_toc(),
			has('index') && m.a11y_navigation_index(),
			has('structuralNavigation') && m.a11y_navigation_headings(),
			has('pageNavigation', 'printPageNumbers', 'pageBreakMarkers') && m.a11y_navigation_pages()
		)
	);

	const richContent = $derived(
		lines(
			has('MathML') && m.a11y_math_mathml(),
			has('latex') && m.a11y_math_latex(),
			has('describedMath') && m.a11y_math_described(),
			has('ChemML') && m.a11y_chemistry(),
			has('longDescription') && m.a11y_long_description(),
			has('closedCaptions', 'openCaptions', 'captions') && m.a11y_captions(),
			has('transcript') && m.a11y_transcript()
		)
	);

	const hazardLines = $derived.by(() => {
		if (
			hazards.has('none') ||
			['noFlashingHazard', 'noMotionSimulationHazard', 'noSoundHazard'].every((name) =>
				hazards.has(name)
			)
		) {
			return [m.a11y_hazards_none()];
		}
		return lines(
			hazards.has('flashing') && m.a11y_hazard_flashing(),
			hazards.has('motionSimulation') && m.a11y_hazard_motion(),
			hazards.has('sound') && m.a11y_hazard_sound(),
			(hazards.has('unknown') || [...hazards].some((name) => name.startsWith('unknown'))) &&
				m.a11y_hazards_unknown()
		);
	});

	const additional = $derived(
		lines(
			has('ARIA') && m.a11y_aria(),
			has('highContrastDisplay') && m.a11y_high_contrast(),
			has('largePrint') && m.a11y_large_print(),
			has('braille') && m.a11y_braille(),
			has('tactileGraphic', 'tactileObject') && m.a11y_tactile(),
			has('signLanguage') && m.a11y_sign_language(),
			has('ttsMarkup') && m.a11y_tts_markup()
		)
	);
</script>

{#snippet part(title: string, lines: string[])}
	{#if lines.length > 0}
		<div class="grid content-start gap-1">
			<h3 class="text-sm font-medium">{title}</h3>
			<ul class="grid gap-0.5 text-sm">
				{#each lines as line (line)}
					<li>{line}</li>
				{/each}
			</ul>
		</div>
	{/if}
{/snippet}

<Dialog.Root>
	<Dialog.Trigger>
		{#snippet child({ props })}
			<Button {...props} data-slot="button" variant="outline">
				<AccessibilityIcon aria-hidden="true" /><SteadyLabel label={m.a11y_title()} />
			</Button>
		{/snippet}
	</Dialog.Trigger>
	<Dialog.Content class="max-h-[85vh] overflow-y-auto sm:max-w-xl">
		<Dialog.Header>
			<Dialog.Title class="text-lg font-semibold">{m.a11y_title()}</Dialog.Title>
		</Dialog.Header>
		<div class="grid gap-4 sm:grid-cols-2">
			{@render part(m.a11y_ways_of_reading(), waysOfReading)}
			{@render part(m.a11y_conformance(), conformance)}
			{@render part(m.a11y_navigation(), navigation)}
			{@render part(m.a11y_rich_content(), richContent)}
			{@render part(m.a11y_hazards(), hazardLines)}
			{@render part(m.a11y_additional(), additional)}
		</div>
		{#if accessibility?.summary}
			<div class="grid gap-1">
				<h3 class="text-sm font-medium">{m.a11y_summary()}</h3>
				<p class="text-sm">{accessibility.summary}</p>
			</div>
		{/if}
		{#if accessibility?.certifier_report}
			<p class="text-sm">
				<a
					class="underline underline-offset-2"
					href={accessibility.certifier_report}
					rel="noopener noreferrer"
					target="_blank"
				>
					{m.a11y_certifier_report()}
				</a>
			</p>
		{/if}
	</Dialog.Content>
</Dialog.Root>
