<script lang="ts">
	import { onMount } from 'svelte';
	import * as f3 from 'family-chart';
	import 'family-chart/styles/family-chart.css';

	import { page } from '$app/state';
	import { goto } from '$app/navigation';
	import type { PageProps } from './$types';

	import Nav from '#lib/components/Nav.svelte';

	let { data }: PageProps = $props();
	let chartContainer: HTMLDivElement;
	let chart: f3.Chart | undefined = $state();
	let personId = $derived(page.url.searchParams.get('person'));

	function selectPerson(id: string) {
		if (personId === id) return;
		const url = new URL(page.url.href);
		url.searchParams.set('person', id);
		void goto(url);
	}

	$effect(() => {
		if (!chart) return;
		if (!personId) {
			chart.updateMainId(data.tree[0].id);
			chart.updateTree();
			return;
		}
		if (!data.tree.some((d) => d.id === personId)) return;
		if (chart.getMainDatum().id === personId) return;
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

		chart.updateTree({ initial: true });
		// selectPerson(chart.getMainDatum().id);
	});
</script>

<div class="page">
	<Nav {personId} />
	<div class="layout">
		<div class="f3" id="FamilyChart" bind:this={chartContainer}></div>
		<aside class="panel">Panel</aside>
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
		background-color: darkgray;
		margin: 4px;
	}

	div.f3 :global(div.card-main .card-inner) {
		outline-color: #e5a100;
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
	}
</style>
