import { error } from '@sveltejs/kit';
import * as f3 from 'family-chart';
import type { PageLoad } from './$types';

export const ssr = false;

export const load: PageLoad = async (event) => {
	// const res = await event.fetch('https://donatso.github.io/family-chart-doc/data/data.json');
	const res = await event.fetch('/test-data.json');
	if (!res.ok) error(res.status, 'failed to load data');
	const json = (await res.json()) as f3.Data;
	return { tree: json };
};
