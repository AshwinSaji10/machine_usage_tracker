import type { Language } from "../auth/session";

export function AppHeader({
    lang,
    signedIn,
    onLanguageChange,
    onLogout,
}: {
    lang: Language;
    signedIn: boolean;
    onLanguageChange: () => void;
    onLogout: () => void;
}) {
    const ml = lang === "ml";
    return (
        <header className="topbar">
            <span className="product">Machine Tracker</span>
            <div className="tools">
                <button onClick={onLanguageChange} lang={ml ? "en" : "ml"}>
                    {ml ? "English" : "മലയാളം"}
                </button>
                {signedIn && <button onClick={onLogout}>{ml ? "പുറത്തുകടക്കുക" : "Sign out"}</button>}
            </div>
        </header>
    );
}
