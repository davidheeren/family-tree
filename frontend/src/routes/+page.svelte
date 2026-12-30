<script lang="ts">
	import { onMount } from 'svelte';
	import * as f3 from 'family-chart';
	import 'family-chart/styles/family-chart.css';

	import { page } from '$app/state';
	import { goto } from '$app/navigation';
	import type { PageProps } from './$types';
	import Fuse from 'fuse.js';

	import Nav from '#lib/components/Nav.svelte';
	import Avatar from '#lib/components/Avatar.svelte';
	import { lifeDates } from '#lib/person.ts';

	let { data }: PageProps = $props();
	let chartContainer: HTMLDivElement;
	let chart: f3.Chart | undefined = $state();
	let personId = $derived.by(() => {
		const id = page.url.searchParams.get('person');
		return id && data.tree.some((d) => d.id === id) ? id : data.tree[0].id;
	});
	let person: f3.Datum = $derived(data.tree.find((p) => p.id === personId)!);

	let fuse = $derived(
		new Fuse(data.tree, {
			keys: ['data.first name', 'data.last name'],
			includeScore: true,
			threshold: 0.3, // 0 = exact only, 1 = match anything
			useTokenSearch: true, // match each word of the query separately: "novak ben"
			tokenMatch: 'all' // every word must match something
		})
	);
	let query = $state('');
	let results = $derived(query ? fuse.search(query) : []);
	let active = $state(0); // index into results of the highlighted row
	let searchInput: HTMLInputElement;

	function onSearchKey(e: KeyboardEvent) {
		if (e.key === 'ArrowDown') active = Math.min(active + 1, results.length - 1);
		else if (e.key === 'ArrowUp') active = Math.max(active - 1, 0);
		else if (e.key === 'Enter' && results.length) {
			selectPerson(results[active].item.id);
			query = '';
		} else return;
		e.preventDefault();
	}

	function selectPerson(id: string) {
		if (personId === id) return;
		const url = new URL(page.url.href);
		url.searchParams.set('person', id);
		void goto(url);
	}

	$effect(() => {
		if (!chart || chart.getMainDatum().id === personId) return;
		chart.updateMainId(personId);
		chart.updateTree();
	});

	onMount(() => {
		chart = f3
			.createChart('#FamilyChart', data.tree)
			.setTransitionTime(500)
			.setAncestryDepth(2)
			.setProgenyDepth(2)
			.setShowSiblingsOfMain(true)
			// Oldest first, so siblings keep their places whoever is main.
			.setSortChildrenFunction(
				(a, b) =>
					String(a.data.birthday || '9999').localeCompare(String(b.data.birthday || '9999')) ||
					a.id.localeCompare(b.id)
			)
			.setSingleParentEmptyCard(false);

		chart
			.setCardHtml()
			.setCardDisplay([
				['first name', 'last name'],
				(d: f3.Datum) => String(d.data.birthday ?? '').slice(0, 4)
			])
			.setMiniTree(true) // tree icon on cards with relatives not shown
			.setOnHoverPathToMain()
			.setOnCardClick((_e: MouseEvent, d: f3.TreeDatum) => {
				selectPerson(d.data.id);
			});

		chart.updateMainId(personId);
		chart.updateTree({ initial: true });
	});
</script>

<svelte:window
	onkeydown={(e: KeyboardEvent) => {
		if ((e.ctrlKey || e.metaKey) && e.key === 'k') {
			e.preventDefault();
			searchInput.focus();
		}
	}}
/>

<div class="page">
	<Nav {personId} />
	<div class="layout">
		<div class="f3" id="FamilyChart" bind:this={chartContainer}></div>
		<aside class="panel">
			<h1>{person.data['first name']} {person.data['last name']}</h1>
			<Avatar {person} />
			<p>{lifeDates(person, true)}</p>
			<a role="button" href="/people/{person.id}">Details</a>
			<input
				type="search"
				placeholder="Search people"
				bind:this={searchInput}
				bind:value={query}
				oninput={() => (active = 0)}
				onkeydown={onSearchKey}
			/>
			<ul>
				{#each results as { item }, n (item.id)}
					<li class={{ active: n === active }}>
						<a href="/?person={item.id}" onclick={() => (query = '')}>
							{item.data['first name']}
							{item.data['last name']}
						</a>
					</li>
				{/each}
			</ul>
		</aside>
	</div>
</div>

<style>
	.page {
		height: 100dvh;
		display: grid;
		grid-template-rows: auto minmax(0, 1fr);
	}

	.layout {
		display: grid;
		grid-template-columns: minmax(0, 1fr) 300px;
	}

	.panel {
		background-color: var(--pico-card-background-color);
		margin: 4px;
		padding: 4px;
	}

	.panel input {
		margin: 10px 0;
	}

	.panel li {
		padding: 0;
		margin: 0;
	}

	.panel li.active {
		background-color: var(--pico-primary-focus);
		border-radius: var(--pico-border-radius);
	}

	div.f3 :global(div.card-main .card-inner) {
		outline-color: var(--pico-primary);
	}

	@media (max-width: 768px) {
		.layout {
			grid-template-columns: none;
			grid-template-rows: auto minmax(0, 1fr);
		}

		.panel {
			order: -1;
			min-height: 200px;
		}

		.panel :global(.avatar) {
			max-width: 100px;
		}
	}
</style>
