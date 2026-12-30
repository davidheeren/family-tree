<script lang="ts">
	import Nav from '#lib/components/Nav.svelte';
	import Avatar from '#lib/components/Avatar.svelte';
	import { lifeDates } from '#lib/person.ts';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();
	let person = $derived(data.person);
</script>

<div class="page">
	<Nav personId={person.id} />
	<div class="layout">
		<h1>
			{[person.data['first name'], person.data['middle name'], person.data['last name']]
				.filter(Boolean)
				.join(' ')}
		</h1>
		<Avatar {person} />
		<p>{lifeDates(person)}</p>
		{#if person.data.birthplace}<p>Born in {person.data.birthplace}</p>{/if}
		{#if person.data.deathplace}<p>Died in {person.data.deathplace}</p>{/if}
		<h1>Biography</h1>
		<!-- eslint-disable-next-line svelte/no-at-html-tags -->
		<div>{@html person.data.bio}</div>
	</div>
</div>

<style>
	.layout {
		padding: 20px;
	}
</style>
