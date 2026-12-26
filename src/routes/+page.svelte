<script lang="ts">
	import { onMount } from 'svelte';
	import * as f3 from 'family-chart'; // npm install family-chart@0.9.0 or yarn add family-chart@0.9.0
	import 'family-chart/styles/family-chart.css';

	let chartContainer: HTMLDivElement;

	onMount(() => {
		if (!chartContainer) return;
		fetch('https://donatso.github.io/family-chart-doc/data/data.json')
			.then((res) => res.json() as Promise<f3.Data>)
			.then((data) => create(data))
			.catch((err) => console.error(err));

		function create(data: f3.Data) {
			const chart = f3
				.createChart('#FamilyChart', data)
				.setTransitionTime(500)
				.setAncestryDepth(2)
				.setProgenyDepth(2)
				.setShowSiblingsOfMain(true);

			chart
				.setCardHtml()
				.setCardDisplay([['first name', 'last name'], ['birthday']])
				.setOnHoverPathToMain()
				.setOnCardClick((_e: MouseEvent, d: f3.TreeDatum) => {
					console.log(d.data.id);
					chart.updateMainId(d.data.id);
					chart.updateTree({});
				});

			chart.updateTree({ initial: true });
		}
	});
</script>

<div
	class="f3"
	id="FamilyChart"
	bind:this={chartContainer}
	style="width:100%;height:900px;margin:auto;background-color:rgb(33,33,33);color:#fff;"
></div>
