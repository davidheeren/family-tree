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
			chart.updateTree({ tree_position: 'main_to_middle' });
			return;
		}
		if (!data.tree.some((d) => d.id === personId)) return;
		if (chart.getMainDatum().id === personId) return;
		chart.updateMainId(personId);
		chart.updateTree({ tree_position: 'main_to_middle' });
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

<Nav {personId} />

<div
	class="f3"
	id="FamilyChart"
	bind:this={chartContainer}
	style="width:100%;height:900px;margin:auto;"
></div>

<style>
	:global(body) {
		background-color: rgb(33, 33, 33);
		color:#fff;
	}
	div.f3 :global(div.card-main .card-inner) {
		outline-color: #e5a100;
	}
</style>
