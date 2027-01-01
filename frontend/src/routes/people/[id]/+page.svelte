<script lang="ts">
	import Nav from '#lib/components/Nav.svelte';
	import Avatar from '#lib/components/Avatar.svelte';
	import { formatDate, lifeDates, thumbURL } from '#lib/person.ts';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();
	let person = $derived(data.person);
	let marriages = $derived(
		(person.data.marriages ?? []) as {
			spouse: string;
			name: string;
			date?: string;
			place?: string;
		}[]
	);
	let photos = $derived((person.data.photos ?? []) as string[]);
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
		<div class="facts">
			<p>{lifeDates(person)}</p>
			{#if person.data.birthplace}<p>Born in {person.data.birthplace}</p>{/if}
			{#if person.data.deathplace}<p>Died in {person.data.deathplace}</p>{/if}
			{#each marriages as m (m.spouse)}
				<p>
					Married <a href="/people/{m.spouse}">{m.name}</a>
					{#if m.date}on {formatDate(m.date)}{/if}
					{#if m.place}in {m.place}{/if}
				</p>
			{/each}
		</div>
		<h1>Biography</h1>
		<!-- eslint-disable-next-line svelte/no-at-html-tags -->
		<div>{@html person.data.bio}</div>
		{#if photos.length}
			<h1>Photos</h1>
			<div class="photos">
				{#each photos as src (src)}
					<a href={encodeURI(src)} target="_blank">
						<img src={encodeURI(thumbURL(src))} loading="lazy" decoding="async" alt="" />
					</a>
				{/each}
			</div>
		{/if}
	</div>
</div>

<style>
	.layout {
		padding: 20px;
	}

	.facts {
		margin: 1rem 0 2rem;
	}

	.facts p {
		margin: 0 0 0.25rem;
	}

	.photos {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(160px, 1fr));
		gap: 0.5rem;
	}

	@media (min-width: 1024px) {
		.photos {
			grid-template-columns: repeat(auto-fill, minmax(300px, 1fr));
		}
	}

	.photos img {
		display: block;
		width: 100%;
		aspect-ratio: 1;
		object-fit: cover;
		border-radius: 4px;
	}
</style>
