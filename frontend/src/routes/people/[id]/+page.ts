import { error } from '@sveltejs/kit';
import * as f3 from 'family-chart';
import type { PageLoad } from './$types';

export const ssr = false;
export const prerender = false;

export const load: PageLoad = async (event) => {
	// const res = await event.fetch('/test-data.json');
	const res = await event.fetch('/api/people/' + event.params.id);
	if (!res.ok) error(res.status, 'failed to load data');
	const json = (await res.json()) as f3.Datum;
	return { person: json };
};
