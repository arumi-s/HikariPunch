<script lang="ts">
	import Toolbar from '$lib/components/Toolbar.svelte';
	import type { HTMLAttributes } from 'svelte/elements';
	import { cn } from '$lib/utils';
	import { isWaitingKeyPress, isWaitingMouseClick } from '$lib/stores';

	let { class: className, children }: HTMLAttributes<HTMLDivElement> = $props();
</script>

<main
	class={cn(
		'size-full border border-border grid grid-rows-[auto_1fr]',
		($isWaitingKeyPress || $isWaitingMouseClick) && '**:pointer-events-none',
		className
	)}
>
	<Toolbar />

	{@render children?.()}
</main>
