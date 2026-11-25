import type { Document, Field } from "../../../services/collections.service";
import type { ReferenceOptions } from "../types";

export function RecordInput({
    field,
    record,
    options,
}: {
    field: Field;
    record?: Document;
    options: ReferenceOptions;
}) {
    if (field.type === "password") {
        const required = field.required || (!record && field.requiredOnCreate);
        return (
            <label className="input-label">
                {record ? "New password" : "Password"}
                {required ? " *" : ""}
                <input type="password" name={field.name} autoComplete="new-password" required={required} />
            </label>
        );
    }
    const value = record && Object.hasOwn(record, field.name) ? record[field.name] : undefined;
    if (field.type === "reference" || field.type === "references") {
        const multiple = field.type === "references";
        const choices = options[field.name];
        return (
            <label className="input-label">
                {field.name}
                {field.required ? " *" : ""}
                <select
                    name={field.name}
                    multiple={multiple}
                    required={field.required}
                    defaultValue={multiple ? (Array.isArray(value) ? value : []) : String(value ?? "")}
                >
                    {!multiple && <option value="">Unassigned</option>}
                    {Array.from(choices, ([id, label]) => (
                        <option key={id} value={id}>
                            {label}
                        </option>
                    ))}
                </select>
                {choices.size === 0 && <small>No records in {field.target} yet.</small>}
            </label>
        );
    }
    if (field.type === "boolean" && field.required) {
        return (
            <label className="check">
                <input type="checkbox" name={field.name} defaultChecked={value === true} />
                {field.name}
            </label>
        );
    }
    return (
        <label className="input-label">
            {field.name}
            {field.required ? " *" : ""}
            {field.type === "boolean" ? (
                <select name={field.name} defaultValue={value === undefined ? "" : String(value)}>
                    <option value="">Unset</option>
                    <option value="true">True</option>
                    <option value="false">False</option>
                </select>
            ) : (
                <input
                    name={field.name}
                    type={field.type === "number" ? "number" : "text"}
                    step={field.type === "number" ? "any" : undefined}
                    required={field.required}
                    defaultValue={value === undefined ? "" : String(value)}
                />
            )}
        </label>
    );
}
