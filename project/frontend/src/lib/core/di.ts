import { setContext, getContext } from 'svelte';
import { BackendApiClient } from '../data/clients/backendApiClient';
import { DocumentRepository } from '../data/repositories/documentRepository';
import { ConfigRepository } from '../data/repositories/configRepository';

export interface Dependencies {
	backendApiClient: BackendApiClient;
	documentRepository: DocumentRepository;
	configRepository: ConfigRepository;
}

const DI_KEY = Symbol('APP_DEPENDENCIES');

export function setupDependencies(): Dependencies {
	const backendApiClient = new BackendApiClient('http://localhost:8080/api');
	const documentRepository = new DocumentRepository(backendApiClient);
	const configRepository = new ConfigRepository(backendApiClient);

	const deps: Dependencies = {
		backendApiClient,
		documentRepository,
		configRepository
	};

	setContext(DI_KEY, deps);
	return deps;
}

export function useDependencies(): Dependencies {
	const deps = getContext<Dependencies>(DI_KEY);
	if (!deps) {
		throw new Error('Dependencies not found in context. Make sure setupDependencies() is called at the root.');
	}
	return deps;
}
