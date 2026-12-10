import type { ValidationErrors } from '../types';

export class RequestError extends Error {
    status: number;
    errors: ValidationErrors;

    constructor(status: number, message: string, errors: ValidationErrors = {}) {
        super(message);
        this.name = 'RequestError';
        this.status = status;
        this.errors = errors;
    }
}

function csrfToken(): string | null {
    const meta = document.querySelector<HTMLMetaElement>('meta[name="csrf-token"]');
    if (meta?.content) {
        return meta.content;
    }

    const match = document.cookie.match(/(?:^|;\s*)XSRF-TOKEN=([^;]+)/);

    return match ? decodeURIComponent(match[1]) : null;
}

export function jsonRequestHeaders(): Record<string, string> {
    const headers: Record<string, string> = {
        Accept: 'application/json',
        'Content-Type': 'application/json',
        'X-Requested-With': 'XMLHttpRequest',
    };
    const token = csrfToken();
    if (token) {
        headers['X-CSRF-TOKEN'] = token;
    }

    return headers;
}

export async function request<T>(method: string, url: string, body?: unknown): Promise<T> {
    const response = await fetch(url, {
        method,
        credentials: 'same-origin',
        headers: jsonRequestHeaders(),
        body: body === undefined ? undefined : JSON.stringify(body),
    });

    if (response.status === 204) {
        return undefined as T;
    }

    const payload: unknown = await response.json().catch(() => null);

    if (!response.ok) {
        const data = (payload ?? {}) as { message?: string; errors?: ValidationErrors };
        throw new RequestError(response.status, data.message ?? 'Something went wrong.', data.errors ?? {});
    }

    return payload as T;
}

export function encodeQuery(params: Record<string, string | number | boolean | null | undefined>): string {
    const search = new URLSearchParams();
    for (const [key, value] of Object.entries(params)) {
        if (value === null || value === undefined || value === '' || value === false) {
            continue;
        }
        search.set(key, String(value));
    }
    const query = search.toString();

    return query ? `?${query}` : '';
}
