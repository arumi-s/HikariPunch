import { readable, type Readable } from 'svelte/store';

export function media<const M = true, const N = false>(
	query: string,
	match?: M,
	nomatch?: N
): Readable<M | N> {
	match ??= true as M;
	nomatch ??= false as N;

	return readable<M | N>(nomatch, (set) => {
		if (typeof window === 'undefined') {
			set(nomatch);
			return;
		}

		const handleChange = (event: MediaQueryListEvent) => set(event.matches ? match : nomatch);
		const mediaQueryList = window.matchMedia(query);
		mediaQueryList.addEventListener('change', handleChange);

		set(mediaQueryList.matches ? match : nomatch);

		return () => {
			mediaQueryList.removeEventListener('change', handleChange);
		};
	});
}
