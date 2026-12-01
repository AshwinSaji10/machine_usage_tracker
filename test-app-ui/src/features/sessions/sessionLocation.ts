export function sessionLocation({ clientName, siteName }: { clientName: string; siteName: string }) {
    return [...new Set([clientName, siteName].filter(Boolean))].join(" / ");
}
