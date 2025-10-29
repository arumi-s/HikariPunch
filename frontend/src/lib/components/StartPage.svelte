<script lang="ts">
	import * as Empty from '$lib/components/ui/empty';
	import FolderIcon from '@lucide/svelte/icons/folder';
	import { Button } from '$lib/components/ui/button';
	import { NewProfile, OpenProfilesDir } from '$wailsjs/go/main/App';
	import { selectedProfile } from '$lib/stores';

	async function handleClickAddProfile() {
		const profile = await NewProfile();
		await new Promise((resolve) => setTimeout(resolve, 100));
		$selectedProfile = profile;
	}

	async function handleClickOpenProfilesDir() {
		await OpenProfilesDir();
	}
</script>

<Empty.Root>
	<Empty.Header>
		<Empty.Media variant="icon">
			<FolderIcon />
		</Empty.Media>
		<Empty.Title>No Profiles Yet</Empty.Title>
		<Empty.Description
			>You haven't created any profiles yet. Get started by creating your first profile.</Empty.Description
		>
	</Empty.Header>
	<Empty.Content>
		<div class="flex gap-2">
			<Button onclick={handleClickAddProfile}>Create Profile</Button>
			<Button variant="outline" onclick={handleClickOpenProfilesDir}>Locate Profiles</Button>
		</div>
	</Empty.Content>
</Empty.Root>
