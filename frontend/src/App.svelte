<script lang="ts">
	import { onMount } from 'svelte';
	import { GetProfiles, GetSettings } from '$wailsjs/go/main/App';
	import { EventsOn } from '$wailsjs/runtime/runtime';
	import { profiles, isListenerActive, selectedProfile, settings } from '$lib/stores';
	import Layout from '$lib/components/Layout.svelte';
	import ProfilePage from '$lib/components/ProfilePage.svelte';
	import StartPage from '$lib/components/StartPage.svelte';
	import type { main } from '$wailsjs/go/models';
	import { derived } from 'svelte/store';
	import { media } from '$lib/media';

	async function getProfiles() {
		try {
			$profiles = await GetProfiles();
		} catch (error) {
			console.error(error);
		}
	}
	async function getSettings() {
		$settings = await GetSettings();
	}

	const isDark = derived(
		[settings, media('(prefers-color-scheme: dark)', true, false)],
		([settings, dark]) => settings?.theme === 'dark' || (settings?.theme === 'system' && dark)
	);

	$effect(() => {
		if ($isDark) document.documentElement.classList.add('dark');
		else document.documentElement.classList.remove('dark');
	});

	onMount(() => {
		getProfiles();
		getSettings();

		// Listen for backend events
		EventsOn('profilesChanged', getProfiles);
		EventsOn('settingsChanged', (newSettings: main.Settings) => {
			$settings = newSettings;
		});
		EventsOn('listenerStateChanged', (isActive: boolean) => {
			$isListenerActive = isActive;
		});
	});
</script>

<Layout>
	{#if $selectedProfile}
		<ProfilePage profile={$selectedProfile} />
	{:else if $profiles.length === 0}
		<StartPage />
	{/if}
</Layout>
