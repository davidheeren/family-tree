<script lang="ts">
	import favicon from '#lib/assets/favicon.svg';
	import type { LayoutProps } from './$types';
	import '@picocss/pico/css/pico.classless.min.css';

	let { children }: LayoutProps = $props();
</script>

<svelte:head>
	<link rel="icon" href={favicon} />
</svelte:head>

{@render children()}

<style>
	:global(body) {
		margin: 0;
	}

	/* Compact buttons and button-style links everywhere.
	   `:root` raises specificity so this beats Pico's rules regardless of load order. */
	:global(:root button),
	:global(:root [role='button']) {
		--pico-form-element-spacing-vertical: 0.25rem;
		--pico-form-element-spacing-horizontal: 0.75rem;
		font-size: 0.875rem;
	}
</style>
