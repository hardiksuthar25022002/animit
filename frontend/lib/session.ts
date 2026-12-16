import "server-only";

import { cache } from "react";
import { cookies } from "next/headers";

import { API_URL, SESSION_COOKIE } from "@/lib/config";
import type { User } from "@/lib/api";

/**
 * Reads the session cookie and asks the Go API who it belongs to.
 * Runs only on the server so the token never reaches client JavaScript.
 */
export const getCurrentUser = cache(async (): Promise<User | null> => {
  const cookieStore = await cookies();
  const token = cookieStore.get(SESSION_COOKIE)?.value;
  if (!token) {
    return null;
  }

  try {
    const response = await fetch(`${API_URL}/api/auth/me`, {
      headers: { cookie: `${SESSION_COOKIE}=${token}` },
      cache: "no-store",
    });
    if (!response.ok) {
      return null;
    }
    const data = (await response.json()) as { user: User };
    return data.user;
  } catch {
    return null;
  }
});
