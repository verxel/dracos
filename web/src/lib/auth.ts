const TOKEN_KEY = "dracos_token";
const LEGACY_TOKEN_KEY = "dracos_token";
const COOKIE_MAX_AGE = 7 * 24 * 60 * 60; // Seven days, in seconds.

export interface CurrentUser {
  id: string;
  name: string;
  username: string;
  email: string;
  avatar: string;
  role: string;
}

export const auth = {
  getToken(): string | null {
    if (typeof window === "undefined") return null;
    const token = localStorage.getItem(TOKEN_KEY) ?? localStorage.getItem(LEGACY_TOKEN_KEY);
    if (token && !localStorage.getItem(TOKEN_KEY)) this.setToken(token);
    return token ?? (process.env.NEXT_PUBLIC_MOCK === "1" ? "mock-demo" : null);
  },

  setToken(token: string): void {
    localStorage.setItem(TOKEN_KEY, token);
    localStorage.removeItem(LEGACY_TOKEN_KEY);
    // Mirror the token in a cookie so the Next.js server-side proxy can read it.
    document.cookie = `${TOKEN_KEY}=${encodeURIComponent(token)}; path=/; max-age=${COOKIE_MAX_AGE}; SameSite=Lax`;
    document.cookie = `${LEGACY_TOKEN_KEY}=; path=/; max-age=0`;
  },

  clearToken(): void {
    localStorage.removeItem(TOKEN_KEY);
    localStorage.removeItem(LEGACY_TOKEN_KEY);
    document.cookie = `${TOKEN_KEY}=; path=/; max-age=0`;
    document.cookie = `${LEGACY_TOKEN_KEY}=; path=/; max-age=0`;
  },

  // Read the user from the JWT sub claim for display only; this does not verify the signature.
  getCurrentUser(): CurrentUser | null {
    const token = this.getToken();
    if (!token) return null;
    try {
      const parts = token.split(".");
      if (parts.length !== 3) return null;
      // base64url → base64
      const payload = JSON.parse(atob(parts[1].replace(/-/g, "+").replace(/_/g, "/")));
      const subject: string = payload.sub ?? "DRACOS";
      const username = subject === "DRACOS" ? "DRACOS" : subject;
      return { id: "1", name: username, username, email: "", avatar: "", role: "operator" };
    } catch {
      return null;
    }
  },
};
