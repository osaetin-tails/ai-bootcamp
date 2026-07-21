import type { BackendApiClient } from '../clients/backendApiClient';
import type { Config } from '../types';

export class ConfigRepository {
	constructor(private apiClient: BackendApiClient) {}

	async getConfig(): Promise<Config> {
		return this.apiClient.get<Config>('/config');
	}
}
