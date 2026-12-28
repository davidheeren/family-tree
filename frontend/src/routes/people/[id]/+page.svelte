<script lang="ts">
	import Nav from '#lib/components/Nav.svelte';
	import Avatar from '#lib/components/Avatar.svelte';
	import { lifeDates } from '#lib/person.ts';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();
	let person = $derived(data.person);
</script>

<Nav personId={person.id} />
<h1>{person.data['first name']} {person.data['last name']}</h1>
<Avatar {person} />
<p>{lifeDates(person)}</p>

<h1>Lorem ipsum dolor sit amet</h1>
<p>
	Lorem ipsum dolor sit amet, consectetur adipiscing elit. Sed do eiusmod tempor incididunt ut
	labore et dolore magna aliqua.
</p>
