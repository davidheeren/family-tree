<script lang="ts">
	import { page } from '$app/state';

	let copied: boolean = $state(false);
	let timeout: ReturnType<typeof setTimeout>;

	let { personId } = $props();

	async function shareLink() {
		const url = new URL(page.url.href);
		// The token cookie is set by the Go server when someone opens a ?token= link.
		const token = (await cookieStore.get('token'))?.value;
		if (token) url.searchParams.set('token', token);
		try {
			if (typeof navigator.share === 'function') {
				await navigator.share({ title: 'Family tree', url: url.href });
			} else {
				await navigator.clipboard.writeText(url.href);
				copied = true;
				clearTimeout(timeout);
				timeout = setTimeout(() => (copied = false), 2000);
			}
		} catch (err) {
			if (err instanceof DOMException && err.name === 'AbortError') return; // user closed the sheet
			console.error('Failed to share link', err);
		}
	}
</script>

<nav>
	<a role="button" href={personId ? '/?person=' + personId : '/'}>Home</a>
	<button onclick={shareLink}>{copied ? 'Copied!' : 'Share'}</button>
</nav>

<style>
	nav {
		display: flex;
		padding: 4px;
		background-color: var(--pico-card-background-color);
		border-bottom: 1px solid var(--pico-muted-border-color);
	}

	button {
		margin-left: auto;
	}
</style>
