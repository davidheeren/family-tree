<script lang="ts">
	import { onMount } from 'svelte';
	import * as f3 from 'family-chart';
	import 'family-chart/styles/family-chart.css';

	import { page } from '$app/state';
	import { goto } from '$app/navigation';
	import type { PageProps } from './$types';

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
			.setShowSiblingsOfMain(true);

		chart
			.setCardHtml()
			.setCardDisplay([['first name', 'last name'], ['birthday']])
			.setOnHoverPathToMain()
			.setOnCardClick((_e: MouseEvent, d: f3.TreeDatum) => {
				selectPerson(d.data.id);
			});

		chart.updateMainId(personId);
		chart.updateTree({ initial: true });
	});
</script>

<div class="page">
	<Nav {personId} />
	<div class="layout">
		<div class="f3" id="FamilyChart" bind:this={chartContainer}></div>
		<aside class="panel">
			<h1>{person.data['first name']} {person.data['last name']}</h1>
			<Avatar {person} />
			<p>{lifeDates(person)}</p>
			<a role="button" href="/people/{person.id}">Details</a>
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
			max-width: 150px;
		}
	}
</style>
