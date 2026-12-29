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
		<h1>{person.data['first name']} {person.data['last name']}</h1>
		<Avatar {person} />
		<p>{lifeDates(person)}</p>
		<!-- Our own backend renders this from our own .md files. -->
		<!-- eslint-disable-next-line svelte/no-at-html-tags -->
		<div>{@html person.data.bio}</div>
	</div>
</div>

<style>
	.layout {
		padding: 20px;
	}
</style>
