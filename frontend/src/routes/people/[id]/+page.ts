import { error } from '@sveltejs/kit';
import * as f3 from 'family-chart';
import type { PageLoad } from './$types';

export const ssr = false;
export const prerender = false;

export const load: PageLoad = async (event) => {
	const res = await event.fetch('/test-data.json');
	if (!res.ok) error(res.status, 'failed to load data');
	const json = (await res.json()) as f3.Data;
	const p = json.find((p) => p.id === event.params.id);
	if (!p) error(404, 'no person found');
	return { person: p };
};
