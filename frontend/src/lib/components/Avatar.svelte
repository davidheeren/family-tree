<script lang="ts">
	import type * as f3 from 'family-chart';

	let { person }: { person: f3.Datum } = $props();
</script>

{#if person.data.avatar}
	<img class="avatar" src={person.data.avatar} alt="" />
{:else}
	<div class="avatar"></div>
{/if}

<style>
	.avatar {
		display: block;
		width: 100%;
		max-width: 200px;
		aspect-ratio: 1;
		object-fit: cover;
		border-radius: 4px;
		background-color: gray;
	}
</style>
