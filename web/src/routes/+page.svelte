<script lang="ts">
	import * as Card from '#lib/components/ui/card/index.js';
	import { m } from '#lib/paraglide/messages.js';
</script>

<main class="flex min-h-svh items-center justify-center p-6">
	<Card.Root class="w-full max-w-sm">
		<Card.Header>
			<Card.Title>lum</Card.Title>
			<Card.Description>{m.tagline()}</Card.Description>
		</Card.Header>
	</Card.Root>
</main>
