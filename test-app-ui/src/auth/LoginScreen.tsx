import { useState } from "react";
import type { FormEvent } from "react";
import { HttpError, post } from "../lib/http";
import type { Language, User } from "./session";

export default function LoginScreen({ onLogin, lang }: { onLogin: (user: User) => void; lang: Language }) {
    const ml = lang === "ml";
    const [busy, setBusy] = useState(false);
    const [error, setError] = useState("");
    async function submit(e: FormEvent<HTMLFormElement>) {
        e.preventDefault();
        if (busy) return;
        const form = new FormData(e.currentTarget);
        setBusy(true);
        setError("");
        try {
            const user = await post<User>("/api/auth/login", {
                email: form.get("email"),
                password: form.get("password"),
            });
            onLogin(user);
        } catch (err) {
            setError(
                err instanceof HttpError && err.status === 401
                    ? ml
                        ? "ഇമെയിൽ അല്ലെങ്കിൽ പാസ്‌വേഡ് തെറ്റാണ്."
                        : "Email or password is incorrect."
                    : ml
                    ? "സൈൻ ഇൻ ചെയ്യാനായില്ല. വീണ്ടും ശ്രമിക്കുക."
                    : "Could not sign in. Try again."
            );
        } finally {
            setBusy(false);
        }
    }
    return (
        <form className="work-card login" onSubmit={submit}>
            <h1>{ml ? "സൈൻ ഇൻ ചെയ്യുക" : "Sign in"}</h1>
            <label>
                {ml ? "ഇമെയിൽ" : "Email"}
                <input required type="email" name="email" autoComplete="username" />
            </label>
            <label>
                {ml ? "പാസ്‌വേഡ്" : "Password"}
                <input required type="password" name="password" autoComplete="current-password" />
            </label>
            {error && <p role="alert">{error}</p>}
            <button className="primary" disabled={busy}>
                {ml ? "സൈൻ ഇൻ ചെയ്യുക" : "Sign in"}
            </button>
        </form>
    );
}
