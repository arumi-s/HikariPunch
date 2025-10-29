import { writable } from 'svelte/store';
import type { main } from '$wailsjs/go/models';

export const settings = writable<main.Settings>();
export const profiles = writable<main.Profile[]>([]);
export const selectedProfile = writable<main.Profile | null>(null);
export const isListenerActive = writable<boolean>(false);
export const isWaitingKeyPress = writable(false);
export const isWaitingMouseClick = writable(false);
