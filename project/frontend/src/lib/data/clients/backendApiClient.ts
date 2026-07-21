export class BackendApiClient {
	private baseUrl: string;

	constructor(baseUrl: string = 'http://localhost:8080/api') {
		this.baseUrl = baseUrl;
	}

	async get<T>(path: string): Promise<T> {
		const response = await fetch(`${this.baseUrl}${path}`);
		if (!response.ok) {
			throw new Error(`GET ${path} failed: ${response.statusText}`);
		}
		return response.json();
	}

	async post<T>(path: string, body: any): Promise<T> {
		const response = await fetch(`${this.baseUrl}${path}`, {
			method: 'POST',
			headers: { 'Content-Type': 'application/json' },
			body: JSON.stringify(body)
		});
		if (!response.ok) {
			throw new Error(`POST ${path} failed: ${response.statusText}`);
		}
		return response.json();
	}

	async put<T>(path: string, body: any): Promise<T> {
		const response = await fetch(`${this.baseUrl}${path}`, {
			method: 'PUT',
			headers: { 'Content-Type': 'application/json' },
			body: JSON.stringify(body)
		});
		if (!response.ok) {
			throw new Error(`PUT ${path} failed: ${response.statusText}`);
		}
		return response.json();
	}

	async delete(path: string): Promise<void> {
		const response = await fetch(`${this.baseUrl}${path}`, {
			method: 'DELETE'
		});
		if (!response.ok) {
			throw new Error(`DELETE ${path} failed: ${response.statusText}`);
		}
	}
}
