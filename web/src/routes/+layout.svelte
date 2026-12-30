<script lang="ts">
	import './layout.css';
	import favicon from '#lib/assets/favicon.svg';
	import Header from '#lib/components/Header.svelte';
	import Footer from '#lib/components/Footer.svelte';
	import type { LayoutProps } from './$types';

	let { children }: LayoutProps = $props();
</script>

<svelte:head>
	<link rel="icon" href={favicon} />
</svelte:head>

<div class="bg-grain relative flex min-h-screen flex-col bg-ground">
	<Header />
	<main class="relative z-10 mx-auto w-full max-w-4xl flex-1 px-4 py-8">
		{@render children()}
	</main>
	<Footer />
</div>
