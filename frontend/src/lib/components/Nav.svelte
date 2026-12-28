<script lang="ts">
	import { resolve } from '$app/paths';
	import { page } from '$app/state';

	let copied: boolean = $state(false);
	let timeout: ReturnType<typeof setTimeout>;

	async function copyLink() {
		try {
			await navigator.clipboard.writeText(page.url.href);
			copied = true;
			clearTimeout(timeout);
			timeout = setTimeout(() => (copied = false), 2000);
		} catch (err) {
			console.error('Failed to copy link', err);
		}
	}
</script>

<nav>
	<a href={resolve('/')}>Home</a>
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
