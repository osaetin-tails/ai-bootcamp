import type { DocumentRepository } from '$lib/data/repositories/documentRepository';
import type { Document } from '$lib/data/types';

export class DocumentListViewModel {
	// Svelte 5 Runes for reactivity
	documents = $state<Document[]>([]);
	isLoading = $state<boolean>(false);
	error = $state<string | null>(null);

	constructor(private repository: DocumentRepository) {}

	async loadDocuments() {
		this.isLoading = true;
		this.error = null;
		try {
			const response = await this.repository.list();
			this.documents = response.data;
		} catch (err: any) {
			this.error = err.message || 'Failed to load documents';
		} finally {
			this.isLoading = false;
		}
	}

	async deleteDocument(id: string) {
		if (!confirm('Are you sure you want to delete this document?')) return;
		
		try {
			await this.repository.delete(id);
			this.documents = this.documents.filter(doc => doc.id !== id);
		} catch (err: any) {
			this.error = err.message || 'Failed to delete document';
		}
	}
}
