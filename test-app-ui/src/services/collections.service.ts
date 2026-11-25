export type Field = {
    name: string;
    type: "text" | "number" | "boolean" | "reference" | "references" | "password";
    required: boolean;
    requiredOnCreate?: boolean;
    target?: string;
    labelField?: string;
};

export type Collection = { name: string; fields: Field[]; idField?: string };
export type FieldValue = string | number | boolean | string[];
export type Document = { _id: string } & Record<string, FieldValue>;

type RecordValues = Record<string, FieldValue>;

function recordsPath(collection: string) {
    return `/api/collections/${encodeURIComponent(collection)}/records`;
}

async function writeRecord(path: string, method: "POST" | "PUT" | "DELETE", values?: RecordValues) {
    const response = await fetch(path, {
        method,
        headers: values === undefined ? undefined : { "Content-Type": "application/json" },
        body: values === undefined ? undefined : JSON.stringify(values),
    });
    if (!response.ok) {
        const detail = await response.json().catch(() => null);
        throw new Error(detail?.error || "The API could not complete the request (" + response.status + ").");
    }
}

export function createRecord(collection: string, values: RecordValues) {
    return writeRecord(recordsPath(collection), "POST", values);
}

export function updateRecord(collection: string, id: string, values: RecordValues) {
    return writeRecord(`${recordsPath(collection)}/${encodeURIComponent(id)}`, "PUT", values);
}

export function deleteRecord(collection: string, id: string) {
    return writeRecord(`${recordsPath(collection)}/${encodeURIComponent(id)}`, "DELETE");
}
