const paths = {
    database: (
        <>
            <ellipse cx="12" cy="5.5" rx="8" ry="3.5" />
            <path d="M4 5.5v6c0 2 3.6 3.5 8 3.5s8-1.5 8-3.5v-6M4 11.5v6c0 2 3.6 3.5 8 3.5s8-1.5 8-3.5v-6" />
        </>
    ),
    table: (
        <>
            <rect x="3.5" y="4.5" width="17" height="15" rx="2" />
            <path d="M4 10h16M9.5 10v9" />
        </>
    ),
    plus: <path d="M12 5v14M5 12h14" />,
    fields: (
        <>
            <path d="M9 6h11M9 12h11M9 18h11M4 6h.1M4 12h.1M4 18h.1" />
        </>
    ),
    edit: (
        <>
            <path d="m14 5 5 5M4 20l5-1 11-11a2 2 0 0 0-5-5L4 15z" />
        </>
    ),
    trash: (
        <>
            <path d="M3.5 7h17M9 7V4h6v3M6 7l1 13h10l1-13M10 10v7M14 10v7" />
        </>
    ),
    close: <path d="m6 6 12 12M18 6 6 18" />,
    search: (
        <>
            <circle cx="10.5" cy="10.5" r="6.5" />
            <path d="m16 16 4.5 4.5" />
        </>
    ),
    layers: (
        <>
            <path d="m12 3 9 5-9 5-9-5zM3 12l9 5 9-5M3 16l9 5 9-5" />
        </>
    ),
    image: (
        <>
            <rect x="3.5" y="5" width="17" height="14" rx="2" />
            <circle cx="9" cy="10" r="1.5" />
            <path d="m8 16 3.5-3.5L14 15l2-2 3 3" />
        </>
    ),
    history: (
        <>
            <circle cx="12" cy="12" r="8.5" />
            <path d="M12 8v4.5l3 1.5" />
        </>
    ),
};
export function Icon({ name, size = 18 }: { name: keyof typeof paths; size?: number }) {
    return (
        <svg
            aria-hidden="true"
            width={size}
            height={size}
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            strokeWidth="1.65"
            strokeLinecap="round"
            strokeLinejoin="round"
        >
            {paths[name]}
        </svg>
    );
}
