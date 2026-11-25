import type { Language } from "../../auth/session";

export function operatorTime(timestamp: number, lang: Language) {
    return new Date(timestamp).toLocaleTimeString(
        lang === "ml" ? "ml-IN" : "en-IN",
        {
            hour: "2-digit",
            minute: "2-digit",
        },
    );
}
