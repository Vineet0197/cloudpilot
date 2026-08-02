"use client";

import { FormEvent, useState } from "react";
import { KeyRound, LogIn, ShieldCheck, UserPlus } from "lucide-react";
import { loginUser, registerUser } from "@/lib/api";
import type { AuthUserResponse } from "@/lib/types";

export function LoginPanel({ onAuthenticated }: { onAuthenticated: (user: AuthUserResponse) => void }) {
  const [mode, setMode] = useState<"login" | "register">("login");
  const [name, setName] = useState("");
  const [email, setEmail] = useState("");
  const [apiKey, setApiKey] = useState("");
  const [serviceIDs, setServiceIDs] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string>();

  const validEmail = email.includes("@") && email.includes(".");
  const canSubmit = validEmail && apiKey.length >= 8 && (mode === "login" || name.trim().length > 1);

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!canSubmit) {
      return;
    }
    setBusy(true);
    setError(undefined);
    try {
      const user = mode === "register"
        ? await registerUser({ name, email, password: apiKey, service_ids: serviceIDs.split(",").map((item) => item.trim()).filter(Boolean) })
        : await loginUser({ email, password: apiKey });
      onAuthenticated(user);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Authentication failed.");
    } finally {
      setBusy(false);
    }
  }

  return (
    <main className="login-page">
      <form className="login-panel" onSubmit={submit}>
        <div className="login-mark">
          <ShieldCheck size={24} />
        </div>
        <div>
          <h1>CloudPilot</h1>
          <p>{mode === "register" ? "Create your operator account. The backend will issue an API key after registration." : "Sign in to view registered services and operate incidents."}</p>
        </div>
        <div className="mode-tabs">
          <button type="button" className={mode === "login" ? "selected" : ""} onClick={() => setMode("login")}>Sign in</button>
          <button type="button" className={mode === "register" ? "selected" : ""} onClick={() => setMode("register")}>Register</button>
        </div>
        {mode === "register" ? (
          <label>
            <span>Name</span>
            <input autoComplete="name" value={name} onChange={(event) => setName(event.target.value)} placeholder="Your name" />
          </label>
        ) : null}
        {mode === "register" ? (
          <label>
            <span>Registered service IDs</span>
            <input value={serviceIDs} onChange={(event) => setServiceIDs(event.target.value)} placeholder="service-a, service-b" />
          </label>
        ) : null}
        <label>
          <span>Email</span>
          <input autoComplete="email" value={email} onChange={(event) => setEmail(event.target.value)} placeholder="you@example.com" />
        </label>
        <label>
          <span>Password</span>
          <div className="input-with-icon">
            <KeyRound size={16} />
            <input autoComplete={mode === "register" ? "new-password" : "current-password"} type="password" value={apiKey} onChange={(event) => setApiKey(event.target.value)} placeholder="At least 8 characters" />
          </div>
        </label>
        {error ? <div className="header-error">{error}</div> : null}
        <button className="primary-action" type="submit" disabled={!canSubmit || busy}>
          {mode === "register" ? <UserPlus size={16} /> : <LogIn size={16} />}
          {mode === "register" ? "Register" : "Sign in"}
        </button>
      </form>
    </main>
  );
}
