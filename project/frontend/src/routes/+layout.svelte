<script lang="ts">
	import { setupDependencies } from '$lib/core/di';
	import '../app.css';

	let { children } = $props();

	// Initialize the dependency injection container for the application
	setupDependencies();
</script>

<div class="app">
	<header class="app-header">
		<h1>Markdown Knowledge Base</h1>
	</header>
	
	<main class="app-main">
		{@render children()}
	</main>
</div>
