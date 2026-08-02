"use client";

import { useEffect, useMemo, useState } from "react";
import type { AuthUserResponse, Session } from "@/lib/types";

const storageKey = "cloudpilot.session.v1";

export function useSession() {
  const [session, setSession] = useState<Session>();
  const [ready, setReady] = useState(false);

  useEffect(() => {
    const raw = window.localStorage.getItem(storageKey);
    if (raw) {
      try {
        const parsed = JSON.parse(raw) as Session;
        if (parsed.actor && parsed.apiKey && parsed.email) {
          setSession(parsed);
        }
      } catch {
        window.localStorage.removeItem(storageKey);
      }
    }
    setReady(true);
  }, []);

  const authenticated = useMemo(() => Boolean(session?.actor && session?.apiKey), [session]);

  function completeAuth(user: AuthUserResponse) {
    const clean = {
      actor: user.name.trim(),
      apiKey: user.api_key.trim(),
      email: user.email.trim(),
      role: user.role,
      service_ids: user.service_ids ?? []
    };
    if (!clean.actor || !clean.apiKey || !clean.email) {
      return;
    }
    window.localStorage.setItem(storageKey, JSON.stringify(clean));
    setSession(clean);
  }

  function logout() {
    window.localStorage.removeItem(storageKey);
    setSession(undefined);
  }

  return { authenticated, completeAuth, logout, ready, session };
}
