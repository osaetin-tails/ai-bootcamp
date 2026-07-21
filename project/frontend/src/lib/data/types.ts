export interface Document {
	id: string;
	type: string;
	metadata: Record<string, any>;
	content: string;
	created_at: string;
	updated_at: string;
}

export interface DocumentListResponse {
	data: Document[];
	meta: {
		total: number;
		page: number;
		limit: number;
	};
}

export interface FieldDefinition {
	type: 'string' | 'markdown' | 'enum' | 'array';
	required: boolean;
	options?: string[]; // For enum type
}

export interface DocumentType {
	description: string;
	fields: Record<string, FieldDefinition>;
}

export interface Config {
	metadata_requirements: {
		global: string[];
	};
	document_types: Record<string, DocumentType>;
}
