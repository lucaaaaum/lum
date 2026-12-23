<script lang="ts">
	let { target, label }: { target: string; label: string } = $props();

	// Handled here rather than by the browser, so focus lands on the target
	// in every browser and the address keeps no fragment.
	function skip(event: MouseEvent) {
		const element = document.getElementById(target);
		if (!element) {
			return;
		}
		event.preventDefault();
		if (!element.hasAttribute('tabindex') && element.tabIndex < 0) {
			element.tabIndex = -1;
		}
		element.focus();
		element.scrollIntoView({ block: 'start' });
	}
</script>

<a
	href="#{target}"
	onclick={skip}
	class="sr-only z-50 rounded-md bg-background px-3 py-2 text-sm font-medium text-foreground shadow focus:not-sr-only focus:fixed focus:top-2 focus:left-2"
>
	{label}
</a>
