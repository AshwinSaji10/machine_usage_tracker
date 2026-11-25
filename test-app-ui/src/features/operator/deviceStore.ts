import type { DeviceState } from "./types";

function empty(): DeviceState {
    return { snapshot: { asOf: "", sessions: [] }, queue: [] };
}

// A single read/write transaction also serializes changes from other tabs.
export async function deviceState(user: string, edit?: (s: DeviceState) => void): Promise<DeviceState> {
    const db = await new Promise<IDBDatabase>((resolve, reject) => {
        const req = indexedDB.open("machine-tracker", 2);
        req.onupgradeneeded = () => {
            if (!req.result.objectStoreNames.contains("tracking")) req.result.createObjectStore("tracking");
        };
        req.onsuccess = () => resolve(req.result);
        req.onerror = () => reject(req.error);
    });
    try {
        return await new Promise<DeviceState>((resolve, reject) => {
            const tx = db.transaction("tracking", edit ? "readwrite" : "readonly");
            const store = tx.objectStore("tracking");
            let result: DeviceState;
            const req = store.get(user);
            req.onsuccess = () => {
                result = req.result ?? empty();
                if (edit) {
                    edit(result);
                    store.put(result, user);
                }
            };
            tx.oncomplete = () => resolve(result);
            tx.onabort = () => reject(tx.error ?? new Error("Device storage unavailable."));
        });
    } finally {
        db.close();
    }
}
