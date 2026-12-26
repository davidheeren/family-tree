<script lang="ts">
	let count: number = $state(0);
	function increment() {
		count++;
	}
</script>

<h1>Count: {count}</h1>
<button onclick={increment}>Increment</button>
