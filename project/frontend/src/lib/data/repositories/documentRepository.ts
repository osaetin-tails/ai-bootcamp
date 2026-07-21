import type { BackendApiClient } from '../clients/backendApiClient';
import type { Document, DocumentListResponse } from '../types';

export class DocumentRepository {
	constructor(private apiClient: BackendApiClient) {}

	async list(page: number = 1, limit: number = 10): Promise<DocumentListResponse> {
		return this.apiClient.get<DocumentListResponse>(`/documents?page=${page}&limit=${limit}`);
	}

	async get(id: string): Promise<Document> {
		return this.apiClient.get<Document>(`/documents/${id}`);
	}

	async create(doc: Partial<Document>): Promise<Document> {
		return this.apiClient.post<Document>('/documents', doc);
	}

	async update(id: string, doc: Partial<Document>): Promise<Document> {
		return this.apiClient.put<Document>(`/documents/${id}`, doc);
	}

	async delete(id: string): Promise<void> {
		return this.apiClient.delete(`/documents/${id}`);
	}
}
