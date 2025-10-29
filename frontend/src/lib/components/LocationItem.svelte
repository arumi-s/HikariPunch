<script lang="ts">
	import { main } from '$wailsjs/go/models';
	import { isListenerActive, isWaitingKeyPress, isWaitingMouseClick } from '$lib/stores';
	import MousePointer2Icon from '@lucide/svelte/icons/mouse-pointer-2';
	import MousePointerClickIcon from '@lucide/svelte/icons/mouse-pointer-click';
	import { Kbd } from '$lib/components/ui/kbd';
	import * as InputGroup from '$lib/components/ui/input-group';
	import { Input } from '$lib/components/ui/input';
	import { Button } from '$lib/components/ui/button';
	import TrashIcon from '@lucide/svelte/icons/trash';
	import TimerIcon from '@lucide/svelte/icons/timer';
	import { GetNextKeyPressed, GetNextMouseClick } from '$wailsjs/go/main/App';
	import { cn } from '$lib/utils';

	let {
		profile = $bindable(),
		location = $bindable()
	}: {
		profile: main.Profile;
		location: main.Location;
	} = $props();

	let unknownKey = $state(false);
	let unknownMouse = $state(false);

	async function handleClickKey() {
		if ($isWaitingKeyPress) return;
		$isWaitingKeyPress = true;
		unknownKey = true;

		const newKey = await GetNextKeyPressed();
		if (/^[A-Z]$/.test(newKey)) {
			const collision = profile.locations.find((l) => l !== location && l.key === newKey);
			if (collision) collision.key = location.key;
			location.key = newKey;
		}

		unknownKey = false;
		$isWaitingKeyPress = false;
	}

	async function handleClickMouse() {
		if ($isWaitingMouseClick) return;
		$isWaitingMouseClick = true;
		unknownMouse = true;

		const { valid, x, y } = await GetNextMouseClick();
		if (valid) {
			location.x = Math.round(x * 100) / 100;
			location.y = Math.round(y * 100) / 100;
		}

		unknownMouse = false;
		$isWaitingMouseClick = false;
	}

	async function handleClickDelete() {
		profile.locations = profile.locations.filter((l) => l !== location);
	}
</script>

<div class="flex gap-2 text-sm py-2 px-4 border border-border rounded-md items-center">
	<Button
		variant="ghost"
		size="icon"
		class={cn('disabled:opacity-100 group', unknownKey && 'ring-3 ring-destructive/50')}
		onclick={handleClickKey}
		disabled={$isListenerActive}
	>
		<Kbd class="text-lg size-full font-bold group-enabled:bg-transparent"
			>{unknownKey || location.key === '' ? '?' : location.key}</Kbd
		>
	</Button>
	<Button
		variant="ghost"
		size="icon"
		class={cn('disabled:opacity-100', unknownMouse && 'ring-3 ring-destructive/50')}
		onclick={handleClickMouse}
		disabled={$isListenerActive}
	>
		{#if unknownMouse}
			<MousePointerClickIcon />
		{:else}
			<MousePointer2Icon />
		{/if}
	</Button>
	<div class="flex gap-2 items-center">
		<InputGroup.Root class="has-disabled:shadow-none has-disabled:border-transparent">
			<InputGroup.Addon>X</InputGroup.Addon>
			<InputGroup.Input
				class="w-20 text-right disabled:opacity-100 disabled:cursor-auto"
				type="number"
				min={0}
				max={100}
				bind:value={location.x}
				disabled={$isListenerActive}
			/>
			<InputGroup.Addon align="inline-end">%</InputGroup.Addon>
		</InputGroup.Root>
		<InputGroup.Root class="has-disabled:shadow-none has-disabled:border-transparent">
			<InputGroup.Addon>Y</InputGroup.Addon>
			<InputGroup.Input
				class="w-20 text-right disabled:opacity-100 disabled:cursor-auto"
				type="number"
				min={0}
				max={100}
				bind:value={location.y}
				disabled={$isListenerActive}
			/>
			<InputGroup.Addon align="inline-end">%</InputGroup.Addon>
		</InputGroup.Root>
		<InputGroup.Root class="has-disabled:shadow-none has-disabled:border-transparent">
			<InputGroup.Addon>
				<TimerIcon />
			</InputGroup.Addon>
			<InputGroup.Input
				class="w-16 text-right disabled:opacity-100 disabled:cursor-auto"
				type="number"
				min="0"
				step="1"
				bind:value={location.interval}
				disabled={$isListenerActive}
			/>
			<InputGroup.Addon align="inline-end">ms</InputGroup.Addon>
		</InputGroup.Root>
	</div>
	<Input
		id="note"
		placeholder="Note"
		class="disabled:opacity-100 disabled:shadow-none disabled:border-transparent disabled:cursor-auto"
		bind:value={location.name}
		disabled={$isListenerActive}
		autocomplete="off"
	/>
	<Button variant="ghost" size="icon" onclick={handleClickDelete}>
		<TrashIcon />
	</Button>
</div>
