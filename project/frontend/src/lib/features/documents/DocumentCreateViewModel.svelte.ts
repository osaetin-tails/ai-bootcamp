import type { ConfigRepository } from '$lib/data/repositories/configRepository';
import type { DocumentRepository } from '$lib/data/repositories/documentRepository';
import type { Config } from '$lib/data/types';

export class DocumentCreateViewModel {
	config = $state<Config | null>(null);
	selectedType = $state<string>('');
	formData = $state<Record<string, any>>({});
	isLoading = $state<boolean>(false);
	isSubmitting = $state<boolean>(false);
	error = $state<string | null>(null);

	constructor(
		private configRepo: ConfigRepository,
		private documentRepo: DocumentRepository
	) {}

	async loadConfig() {
		this.isLoading = true;
		this.error = null;
		try {
			this.config = await this.configRepo.getConfig();
			// Set a default selected type
			const types = Object.keys(this.config.document_types);
			if (types.length > 0) {
				this.selectedType = types[0];
				this.initializeFormData();
			}
		} catch (err: any) {
			this.error = err.message || 'Failed to load configuration';
		} finally {
			this.isLoading = false;
		}
	}

	onTypeChange() {
		this.initializeFormData();
	}

	private initializeFormData() {
		if (!this.config || !this.selectedType) return;

		const fields = this.config.document_types[this.selectedType].fields;
		const newFormData: Record<string, any> = {};
		
		for (const [key, def] of Object.entries(fields)) {
			if (def.type === 'array') {
				newFormData[key] = ''; // We will bind it to a string input and split by comma later
			} else if (def.type === 'enum' && def.options && def.options.length > 0) {
				newFormData[key] = def.options[0];
			} else {
				newFormData[key] = '';
			}
		}

		// Also initialize global metadata
		for (const key of this.config.metadata_requirements.global) {
			if (key === 'createdAt' || key === 'updatedAt') continue; // Handled by backend
			
			if (key === 'tags') {
				newFormData[key] = '';
			} else if (!newFormData[key]) {
				newFormData[key] = '';
			}
		}

		// Specific fields needed for the payload root
		newFormData['id'] = '';

		this.formData = newFormData;
	}

	async submit() {
		this.isSubmitting = true;
		this.error = null;

		try {
			if (!this.config) throw new Error("Configuration not loaded");
			
			const typeDef = this.config.document_types[this.selectedType];
			
			// Build payload
			const metadata: Record<string, any> = {};
			let content = "";
			
			for (const [key, val] of Object.entries(this.formData)) {
				if (key === 'id') continue;
				
				let fieldDef = typeDef.fields[key];
				let finalVal = val;

				// Global fields fallback
				const isGlobal = this.config.metadata_requirements.global.includes(key);
				if (!fieldDef && isGlobal) {
					if (key === 'tags') {
						fieldDef = { type: 'array', required: false };
					} else {
						fieldDef = { type: 'string', required: true };
					}
				}

				if (fieldDef?.type === 'array') {
					finalVal = typeof val === 'string' ? val.split(',').map(s => s.trim()).filter(s => s) : [];
				}

				if (key === 'content') {
					content = finalVal;
				} else {
					metadata[key] = finalVal;
				}
			}

			const payload = {
				id: this.formData.id,
				type: this.selectedType,
				metadata,
				content
			};

			await this.documentRepo.create(payload);
			return true; // Indicate success
		} catch (err: any) {
			this.error = err.message || 'Failed to create document';
			return false;
		} finally {
			this.isSubmitting = false;
		}
	}
}
