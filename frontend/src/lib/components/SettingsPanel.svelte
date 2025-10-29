<script lang="ts">
	import * as Sheet from '$lib/components/ui/sheet';
	import { Label } from '$lib/components/ui/label';
	import SettingsIcon from '@lucide/svelte/icons/settings';
	import SaveIcon from '@lucide/svelte/icons/save';
	import { Button } from '$lib/components/ui/button';
	import { OpenProfilesDir, UpdateSettings } from '$wailsjs/go/main/App';
	import FolderOpenIcon from '@lucide/svelte/icons/folder-open';
	import { Input } from '$lib/components/ui/input';
	import { settings } from '$lib/stores';
	import * as Select from '$lib/components/ui/select';
	import SunMoonIcon from '@lucide/svelte/icons/sun-moon';
	import MoonIcon from '@lucide/svelte/icons/moon';
	import SunIcon from '@lucide/svelte/icons/sun';
	import GithubIcon from '@lucide/svelte/icons/github';
	import * as InputGroup from '$lib/components/ui/input-group';

	async function handleClickOpenProfilesDir() {
		await OpenProfilesDir();
	}

	async function handleClickSave() {
		await UpdateSettings(newSettings);
	}

	let newSettings = $state($settings);

	const themeOptions = [
		{
			icon: SunMoonIcon,
			value: 'system',
			label: 'System'
		},
		{
			icon: MoonIcon,
			value: 'dark',
			label: 'Dark'
		},
		{
			icon: SunIcon,
			value: 'light',
			label: 'Light'
		}
	];
	const themeTrigger = $derived(themeOptions.find((option) => option.value === newSettings.theme));
</script>

<Sheet.Root
	onOpenChange={() => {
		newSettings = $settings;
	}}
>
	<Sheet.Trigger>
		{#snippet child({ props })}
			<Button {...props} variant="ghost" size="icon">
				<SettingsIcon />
			</Button>
		{/snippet}
	</Sheet.Trigger>
	<Sheet.Content side="right">
		<Sheet.Header>
			<Sheet.Title class="flex gap-2 items-center">
				<SettingsIcon class="shrink-0 size-4" />
				<div>Settings</div>
			</Sheet.Title>
		</Sheet.Header>
		<div class="grid flex-1 auto-rows-min gap-6 px-4 overflow-auto">
			<div class="gap-3 grid items-center">
				<Label for="theme" class="font-bold">Theme</Label>
				<Select.Root type="single" bind:value={newSettings.theme}>
					<Select.Trigger class="w-full">
						{#if themeTrigger}{@const Icon = themeTrigger.icon}
							<div class="flex items-center gap-2">
								<Icon />
								{themeTrigger.label}
							</div>
						{:else}
							Select a theme
						{/if}
					</Select.Trigger>

					<Select.Content>
						{#each themeOptions as themeOption (themeOption.value)}
							<Select.Item value={themeOption.value}>
								{@const Icon = themeOption.icon}
								<Icon />
								{themeOption.label}
							</Select.Item>
						{/each}
					</Select.Content>
				</Select.Root>
			</div>

			<div class="gap-3 grid items-center">
				<Label for="defaultInterval" class="font-bold">Default Interval</Label>
				<InputGroup.Root>
					<InputGroup.Input
						class="text-right"
						type="number"
						min="10"
						step="1"
						bind:value={newSettings.defaultInterval}
					/>
					<InputGroup.Addon align="inline-end">ms</InputGroup.Addon>
				</InputGroup.Root>
			</div>

			<div class="gap-3 grid items-center grid-cols-[1fr_auto]">
				<Label for="profilesDir" class="col-span-2 font-bold">Profiles Folder</Label>
				<Input id="profilesDir" type="text" bind:value={newSettings.profilesDir} class="w-full" />
				<Button variant="outline" onclick={handleClickOpenProfilesDir}>
					<FolderOpenIcon />
					Open
				</Button>
			</div>

			<div class="gap-3 grid items-center">
				<Label class="font-bold">About</Label>
				<div class="flex items-center gap-2">
					HikariPunch
					<Button
						variant="link"
						size="icon-sm"
						href="https://github.com/arumi-s/HikariPunch"
						target="_blank"
						rel="noopener noreferrer"
					>
						<GithubIcon class="size-4" />
					</Button>
				</div>
			</div>

			<div class="gap-3 grid items-center">
				<Label class="font-bold">Author</Label>
				<div class="flex items-center gap-2">
					Arumi Sakura
					<Button
						variant="link"
						size="icon-sm"
						href="https://github.com/arumi-s"
						target="_blank"
						rel="noopener noreferrer"
					>
						<GithubIcon class="size-4" />
					</Button>
				</div>
			</div>
		</div>
		<Sheet.Footer>
			<Sheet.Close>
				{#snippet child({ props })}
					<Button
						{...props}
						variant="default"
						onclick={async (event) => {
							await handleClickSave();
							if ('onclick' in props && typeof props.onclick === 'function') {
								await props.onclick?.(event);
							}
						}}
					>
						<SaveIcon />
						Save
					</Button>
				{/snippet}
			</Sheet.Close>
		</Sheet.Footer>
	</Sheet.Content>
</Sheet.Root>
