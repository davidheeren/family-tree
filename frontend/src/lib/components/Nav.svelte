<script lang="ts">
	import { page } from '$app/state';

	let copied: boolean = $state(false);
	let timeout: ReturnType<typeof setTimeout>;

	let { personId } = $props();

	async function copyLink() {
		const url = new URL(page.url.href);
		url.searchParams.set('token', '1234');
		try {
			await navigator.clipboard.writeText(url.href);
			copied = true;
			clearTimeout(timeout);
			timeout = setTimeout(() => (copied = false), 2000);
		} catch (err) {
			console.error('Failed to copy link', err);
		}
	}
</script>

<nav>
	<a href={personId ? '/?person=' + personId : '/'}>Home</a>
	<button onclick={copyLink}>{copied ? 'Copied!' : 'Share'}</button>
</nav>

<style>
	nav {
		display: flex;
	}

	button {
		margin-left: auto;
	}
</style>
