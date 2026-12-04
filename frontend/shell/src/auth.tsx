import { create } from "zustand";
import {
  setAuthToken,
  getAuthToken,
  getConfig,
  apiFetch,
} from "@campus-pulse/api";
import { instrumentedFetch } from "@campus-pulse/telemetry";
import type { ReactNode } from "react";
import { Navigate, useLocation } from "react-router-dom";

export type Role = "user" | "organiser" | "admin";

export interface SessionUser {
  name: string;
  studentNumber: string;
  email: string;
  role: Role;
}

interface AuthState {
  user: SessionUser | null;
  completeSignIn: (token: string) => Promise<SessionUser>;
  restoreSession: () => Promise<void>;
  signOut: () => void;
}

const USER_KEY = "cp_auth_user";

interface MeResponse {
  id: string;
  name: string;
  email: string;
  studentNumber: string;
  role: Role;
}

/**
 * Session store. Profiles are confirmed by the backend
 * before granting access to protected routes.
 */
export const useAuth = create<AuthState>((set, get) => ({
  user: null,

  completeSignIn: async (token) => {
    setAuthToken(token);

    try {
      const me = await apiFetch<MeResponse>("/auth/me");

      if (getAuthToken() !== token) {
        throw new Error("Session changed during authentication");
      }

      const user: SessionUser = {
        name: me.name,
        studentNumber: me.studentNumber,
        email: me.email,
        role: me.role,
      };

      window.localStorage.setItem(
        USER_KEY,
        JSON.stringify(user),
      );

      set({ user });

      return user;
    } catch (error) {
      if (getAuthToken() === token) {
        get().signOut();
      }

      throw error;
    }
  },

  // Validate the stored session before rendering protected pages.
  restoreSession: async () => {
    const token = getAuthToken();

    if (!token) {
      get().signOut();
      return;
    }

    try {
      await get().completeSignIn(token);
    } catch (error) {
      console.warn("Session restoration failed", error);
    }
  },

  signOut: () => {
    window.localStorage.removeItem(USER_KEY);
    setAuthToken(null);
    set({ user: null });
  },
}));

export function googleLoginUrl(): string {
  const url = new URL(
    `${getConfig().gatewayUrl}/auth/google/login`,
    window.location.origin,
  );

  url.searchParams.set("origin", window.location.origin);

  return url.toString();
}

/** Dev-only login: requires ALLOW_DEV_LOGIN=true. */
export async function devLogin(email: string): Promise<string> {
  const { gatewayUrl } = getConfig();

  const response = await instrumentedFetch(
    new URL(
      `${gatewayUrl}/auth/dev-login`,
      window.location.origin,
    ),
    {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
      },
      body: JSON.stringify({ email }),
    },
  );

  if (!response.ok) {
    throw new Error(`dev login failed (${response.status})`);
  }

  const body = (await response.json()) as {
    token?: string;
  };

  if (!body.token) {
    throw new Error(
      "Dev login failed - is ALLOW_DEV_LOGIN enabled?",
    );
  }

  return body.token;
}

/** Roles are cumulative: admin > organiser > user. */
const ROLE_RANK: Record<Role, number> = {
  user: 1,
  organiser: 2,
  admin: 3,
};

export function RequireRole({
  requiredRole,
  children,
}: {
  requiredRole: Role;
  children: ReactNode;
}) {
  const user = useAuth((s) => s.user);
  const location = useLocation();

  if (!user) {
    return (
      <Navigate
        to="/login"
        state={{ from: location.pathname }}
        replace
      />
    );
  }

  if (ROLE_RANK[user.role] < ROLE_RANK[requiredRole]) {
    return <Navigate to="/forbidden" replace />;
  }

  return <>{children}</>;
}