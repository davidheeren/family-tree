<script lang="ts">
	import { page } from '$app/state';

	let copied: boolean = $state(false);
	let timeout: ReturnType<typeof setTimeout>;

	let { personId } = $props();

	async function shareLink() {
		const url = new URL(page.url.href);
		url.searchParams.set('token', '1234');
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
	<a href={personId ? '/?person=' + personId : '/'}>Home</a>
	<button onclick={shareLink}>{copied ? 'Copied!' : 'Share'}</button>
</nav>

<style>
	nav {
		margin: 4px;
		display: flex;
	}

	button {
		margin-left: auto;
		--pico-form-element-spacing-vertical: 0.25rem;
		--pico-form-element-spacing-horizontal: 0.75rem;
		font-size: 0.875rem;
	}
</style>
