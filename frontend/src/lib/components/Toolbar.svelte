<script lang="ts" module>
	declare global {
		interface Window {
			runtime: {
				WindowMinimise: () => void;
				WindowMaximise: () => void;
				Quit: () => void;
			};
		}
	}
</script>

<script lang="ts">
	import { Button } from '$lib/components/ui/button';
	import ProfileSelector from '$lib/components/ProfileSelector.svelte';
	import Label from '$lib/components/ui/label/label.svelte';
	import { NewProfile, SetSelectedProfile } from '$wailsjs/go/main/App';
	import { profiles, selectedProfile } from '$lib/stores';
	import XIcon from '@lucide/svelte/icons/x';
	import PlusIcon from '@lucide/svelte/icons/plus';
	import LogoHikari from '$assets/images/logo-hikari.png';
	import LogoHikariDark from '$assets/images/logo-hikari-dark.png';
	import SettingsPanel from './SettingsPanel.svelte';

	let selectedProfileId = $derived($selectedProfile?.id ?? $profiles[0]?.id ?? '');
	let profile = $derived($profiles.find((p) => p.id === selectedProfileId));
	$effect(() => {
		if (profile) {
			$selectedProfile = profile;
			SetSelectedProfile(profile);
		} else {
			$selectedProfile = null;
		}
	});

	async function handleClickAddProfile() {
		const profile = await NewProfile();
		await new Promise((resolve) => setTimeout(resolve, 100));
		$selectedProfile = profile;
	}
</script>

<nav
	class="group/navigation-menu pl-4 pr-2 pt-1 relative flex w-full flex-1 items-center border-b border-border flex-wrap"
	style="--wails-draggable:drag"
>
	<div class="text-lg font-bold select-none pointer-events-none shrink-0">
		<img src={LogoHikari} alt="HikariPunch" class="h-14 -mb-1 w-auto dark:hidden" />
		<img src={LogoHikariDark} alt="HikariPunch" class="h-14 -mb-1 w-auto not-dark:hidden" />
	</div>

	<div class="flex gap-3 ml-auto items-center" style="--wails-draggable:no-drag">
		<Label>Profile:</Label>
		<ProfileSelector bind:value={selectedProfileId} />
		<div class="flex gap-1 items-center">
			<Button variant="outline" size="icon" onclick={handleClickAddProfile}>
				<PlusIcon />
			</Button>
			<SettingsPanel />
			<Button
				variant="ghost"
				size="icon"
				class="hover:bg-destructive/90 dark:hover:bg-destructive/60 hover:text-white"
				onclick={() => window.runtime.Quit()}
			>
				<XIcon />
			</Button>
		</div>
	</div>
</nav>
