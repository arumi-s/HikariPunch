<script lang="ts">
	import * as Select from '$lib/components/ui/select';
	import { profiles } from '$lib/stores';

	let {
		value = $bindable('')
	}: {
		value?: string;
	} = $props();

	const triggerContent = $derived(
		$profiles.find((f) => f.id === value)?.name ?? 'Select a profile'
	);
</script>

<Select.Root type="single" bind:value>
	<Select.Trigger class="w-64">{triggerContent}</Select.Trigger>
	<Select.Content>
		{#if $profiles.length === 0}
			<Select.Label class="text-center">No Profiles</Select.Label>
		{:else}
			{#each $profiles as profile (profile.id)}
				<Select.Item value={profile.id}>{profile.name}</Select.Item>
			{/each}
		{/if}
	</Select.Content>
</Select.Root>
