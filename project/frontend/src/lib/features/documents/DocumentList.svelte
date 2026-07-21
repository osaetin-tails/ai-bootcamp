<script lang="ts">
	import { useDependencies } from '$lib/core/di';
	import { DocumentListViewModel } from './DocumentListViewModel.svelte';

	const { documentRepository } = useDependencies();
	const vm = new DocumentListViewModel(documentRepository);

	// Load data on mount
	$effect(() => {
		vm.loadDocuments();
	});
</script>

<div class="document-list-container">
	<div class="header-actions">
		<h2>Documents</h2>
		<a href="/documents/new" class="btn btn-primary">Create New</a>
	</div>

	{#if vm.error}
		<div class="error-banner">
			{vm.error}
		</div>
	{/if}

	{#if vm.isLoading}
		<div class="loading-state">Loading documents...</div>
	{:else if vm.documents.length === 0}
		<div class="empty-state">No documents found. Create one to get started.</div>
	{:else}
		<div class="grid">
			{#each vm.documents as doc}
				<div class="card">
					<div class="card-header">
						<h3 class="card-title">{doc.metadata.title || doc.id}</h3>
						<span class="badge">{doc.type}</span>
					</div>
					<div class="card-body">
						<p class="text-sm text-muted">Created: {new Date(doc.created_at).toLocaleDateString()}</p>
					</div>
					<div class="card-footer">
						<button class="btn btn-secondary btn-sm">Edit</button>
						<button class="btn btn-danger btn-sm" onclick={() => vm.deleteDocument(doc.id)}>Delete</button>
					</div>
				</div>
			{/each}
		</div>
	{/if}
</div>
