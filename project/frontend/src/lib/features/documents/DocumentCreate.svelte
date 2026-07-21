<script lang="ts">
	import { useDependencies } from '$lib/core/di';
	import { DocumentCreateViewModel } from './DocumentCreateViewModel.svelte';
	import { goto } from '$app/navigation';

	const { configRepository, documentRepository } = useDependencies();
	const vm = new DocumentCreateViewModel(configRepository, documentRepository);

	$effect(() => {
		vm.loadConfig();
	});

	async function handleSubmit() {
		const success = await vm.submit();
		if (success) {
			goto('/');
		}
	}
</script>

<div class="document-create-container">
	<div class="header-actions">
		<h2>Create New Document</h2>
		<a href="/" class="btn btn-secondary">Back</a>
	</div>

	{#if vm.error}
		<div class="error-banner">
			{vm.error}
		</div>
	{/if}

	{#if vm.isLoading || !vm.config}
		<div class="loading-state">Loading configuration...</div>
	{:else}
		<form class="card" onsubmit={(e) => { e.preventDefault(); handleSubmit(); }}>
			<div class="card-body form-grid">
				
				<div class="form-group">
					<label for="doc-type">Document Type</label>
					<select id="doc-type" bind:value={vm.selectedType} onchange={() => vm.onTypeChange()} class="form-control">
						{#each Object.entries(vm.config.document_types) as [key, typeDef]}
							<option value={key}>{key} - {typeDef.description}</option>
						{/each}
					</select>
				</div>

				<div class="form-group">
					<label for="doc-id">Document ID <span class="required">*</span></label>
					<input id="doc-id" type="text" bind:value={vm.formData.id} class="form-control" required placeholder="e.g., my-new-article" />
				</div>

				<hr class="divider" />

				<h3 class="section-title">Fields</h3>

				{#if vm.selectedType && vm.config.document_types[vm.selectedType]}
					{@const typeDef = vm.config.document_types[vm.selectedType]}
					
					<!-- Dynamically render fields -->
					{#each Object.entries(typeDef.fields) as [fieldName, fieldDef]}
						<div class="form-group">
							<label for={`field-${fieldName}`}>
								{fieldName.charAt(0).toUpperCase() + fieldName.slice(1)}
								{#if fieldDef.required}<span class="required">*</span>{/if}
							</label>

							{#if fieldDef.type === 'string'}
								<input id={`field-${fieldName}`} type="text" bind:value={vm.formData[fieldName]} class="form-control" required={fieldDef.required} />
							{:else if fieldDef.type === 'enum'}
								<select id={`field-${fieldName}`} bind:value={vm.formData[fieldName]} class="form-control" required={fieldDef.required}>
									{#each fieldDef.options || [] as opt}
										<option value={opt}>{opt}</option>
									{/each}
								</select>
							{:else if fieldDef.type === 'array'}
								<input id={`field-${fieldName}`} type="text" bind:value={vm.formData[fieldName]} class="form-control" placeholder="Comma separated values" required={fieldDef.required} />
							{:else if fieldDef.type === 'markdown'}
								<textarea id={`field-${fieldName}`} bind:value={vm.formData[fieldName]} class="form-control" rows="8" required={fieldDef.required}></textarea>
							{/if}
						</div>
					{/each}
				{/if}
				
				<!-- Global Metadata Requirements -->
				<hr class="divider" />
				<h3 class="section-title">Global Metadata</h3>
				
				{#each vm.config.metadata_requirements.global as globalField}
					{#if globalField !== 'createdAt' && globalField !== 'updatedAt'}
						<!-- Only render if it wasn't already rendered by the type fields -->
						{#if !vm.config.document_types[vm.selectedType]?.fields[globalField]}
							<div class="form-group">
								<label for={`global-${globalField}`}>
									{globalField.charAt(0).toUpperCase() + globalField.slice(1)}
									<span class="required">*</span>
								</label>
								<input id={`global-${globalField}`} type="text" bind:value={vm.formData[globalField]} class="form-control" required />
								{#if globalField === 'tags'}
									<small class="help-text">Comma separated values</small>
								{/if}
							</div>
						{/if}
					{/if}
				{/each}

			</div>
			<div class="card-footer">
				<button type="submit" class="btn btn-primary" disabled={vm.isSubmitting}>
					{vm.isSubmitting ? 'Saving...' : 'Save Document'}
				</button>
			</div>
		</form>
	{/if}
</div>

<style>
	.form-grid {
		display: flex;
		flex-direction: column;
		gap: 1.5rem;
	}
	.form-group {
		display: flex;
		flex-direction: column;
		gap: 0.5rem;
	}
	label {
		font-weight: 500;
		font-size: 0.875rem;
	}
	.required {
		color: var(--danger-color);
	}
	.form-control {
		padding: 0.5rem;
		border: 1px solid var(--border-color);
		border-radius: 0.375rem;
		background-color: var(--bg-primary);
		color: var(--text-primary);
		font-family: inherit;
		font-size: 0.875rem;
	}
	.form-control:focus {
		outline: 2px solid var(--primary-color);
		outline-offset: -1px;
	}
	textarea.form-control {
		resize: vertical;
		font-family: monospace;
	}
	.divider {
		border: 0;
		border-top: 1px solid var(--border-color);
		margin: 1rem 0;
	}
	.section-title {
		font-size: 1rem;
		font-weight: 600;
		color: var(--text-secondary);
		margin-bottom: 0.5rem;
	}
	.help-text {
		font-size: 0.75rem;
		color: var(--text-secondary);
	}
</style>
