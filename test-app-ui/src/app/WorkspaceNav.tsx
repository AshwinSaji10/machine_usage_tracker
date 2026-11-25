import type { availableWorkspaces, WorkspaceId } from "./workspaces";

export function WorkspaceNav({
    items,
    current,
    onSelect,
}: {
    items: ReturnType<typeof availableWorkspaces>;
    current: WorkspaceId;
    onSelect: (id: WorkspaceId) => void;
}) {
    if (items.length < 2) return null;
    return (
        <nav>
            {items.map(({ id, label }) => (
                <button key={id} aria-pressed={current === id} onClick={() => onSelect(id)}>
                    {label}
                </button>
            ))}
        </nav>
    );
}
