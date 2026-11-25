export class HttpError extends Error {
    status: number;
    constructor(status: number, message: string) {
        super(message);
        this.status = status;
    }
}

export async function request<T>(path: string, init?: RequestInit): Promise<T> {
    const response = await fetch(path, { ...init, credentials: "same-origin", cache: "no-store" });
    if (!response.ok) {
        const body = await response.json().catch(() => null);
        throw new HttpError(response.status, body?.error ?? "Request failed.");
    }
    return response.status === 204 ? (undefined as T) : response.json();
}

export function post<T>(path: string, body: unknown) {
    return request<T>(path, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(body),
    });
}
