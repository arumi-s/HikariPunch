<script lang="ts">
	import {
		DeleteProfile,
		DuplicateProfile,
		SaveProfile,
		StartListener,
		StopListener
	} from '$wailsjs/go/main/App';
	import { main } from '$wailsjs/go/models';
	import { isListenerActive, selectedProfile, settings } from '$lib/stores';
	import { Switch } from '$lib/components/ui/switch';
	import { Label } from '$lib/components/ui/label';
	import { Button } from '$lib/components/ui/button';
	import { Input } from '$lib/components/ui/input';
	import LocationItem from './LocationItem.svelte';
	import PlusIcon from '@lucide/svelte/icons/plus';
	import RotateCcwIcon from '@lucide/svelte/icons/rotate-ccw';
	import SaveIcon from '@lucide/svelte/icons/save';
	import TrashIcon from '@lucide/svelte/icons/trash';
	import CopyIcon from '@lucide/svelte/icons/copy';

	let {
		profile: staleProfile
	}: {
		profile: main.Profile;
	} = $props();

	let profile = $state(staleProfile);
	let modified = $derived(JSON.stringify(profile) !== JSON.stringify(staleProfile));
	$effect(() => {
		profile = staleProfile;
		modified = false;
	});

	function getActive() {
		return $isListenerActive;
	}

	function setActive(value: boolean) {
		if (modified) return;
		if (value) StartListener();
		else StopListener();
	}

	async function handleClickCopy() {
		const newProfile = await DuplicateProfile(profile);
		await new Promise((resolve) => setTimeout(resolve, 100));
		$selectedProfile = newProfile;
	}

	async function handleClickDelete() {
		await DeleteProfile(profile.id);
	}

	async function handleClickSave() {
		await SaveProfile(profile);
	}

	async function handleClickCancel() {
		profile = staleProfile;
	}

	async function handleClickAddLocation() {
		profile.locations.push({
			name: '',
			x: 50,
			y: 50,
			key: '',
			interval: $settings.defaultInterval
		});
	}
</script>

<div class="grid grid-rows-[auto_1fr] overflow-hidden">
	<div class="p-4 flex gap-3 items-center">
		<div class="flex gap-2 items-center">
			<Input
				id="name"
				placeholder="Profile Name"
				class="disabled:opacity-100 disabled:shadow-none disabled:border-transparent disabled:cursor-auto"
				bind:value={profile.name}
				disabled={$isListenerActive}
				autocomplete="off"
			/>
		</div>
		<div class="mx-auto"></div>
		<div class="flex gap-2 items-center">
			<Button variant="outline" size="icon" onclick={handleClickCopy} disabled={$isListenerActive}>
				<CopyIcon />
			</Button>
			<Button
				variant="outline"
				size="icon"
				onclick={handleClickDelete}
				disabled={$isListenerActive}
			>
				<TrashIcon />
			</Button>
			<Button variant="outline" size="icon" onclick={handleClickCancel} disabled={!modified}>
				<RotateCcwIcon />
			</Button>
			<Button variant="default" size="icon" onclick={handleClickSave} disabled={!modified}>
				<SaveIcon />
			</Button>
			<Label for="active">Activate</Label>
			<Switch
				id="active"
				class="text-hikari"
				bind:checked={getActive, setActive}
				disabled={modified}
			/>
		</div>
	</div>
	<div class="overflow-auto pb-4 px-4 gap-3 flex flex-col">
		{#each profile.locations as location, i (i)}
			{#if location}
				<LocationItem bind:profile bind:location={profile.locations[i]} />
			{/if}
		{/each}
		{#if !$isListenerActive}
			<Button variant="outline" onclick={handleClickAddLocation}>
				<PlusIcon />
			</Button>
		{/if}
	</div>
</div>
