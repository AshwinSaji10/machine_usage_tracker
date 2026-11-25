import type { Collection, FieldValue } from "../../services/collections.service";

export function recordValues(collection: Collection, form: FormData) {
    const entries: [string, FieldValue][] = [];
    for (const field of collection.fields) {
        const value = form.get(field.name);
        if (field.type === "references") entries.push([field.name, form.getAll(field.name).map(String)]);
        else if (field.type === "boolean" && field.required) entries.push([field.name, value === "on"]);
        else if (value !== "" && value !== null) {
            entries.push([
                field.name,
                field.type === "number"
                    ? Number(value)
                    : field.type === "boolean"
                    ? value === "true"
                    : String(value),
            ]);
        }
    }
    return Object.fromEntries(entries);
}
