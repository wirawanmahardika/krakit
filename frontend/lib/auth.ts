export const SESSION_ROLE_COOKIE = "krakit_role";

const TOKEN_STORAGE_KEY = "token";
const ROLE_STORAGE_KEY = "role";
const SESSION_COOKIE_MAX_AGE = 60 * 60 * 24 * 7; // 7 days

function setRoleCookie(role: string) {
  if (typeof document === "undefined") return;
  const secure =
    typeof window !== "undefined" && window.location.protocol === "https:"
      ? "; Secure"
      : "";
  document.cookie = `${SESSION_ROLE_COOKIE}=${encodeURIComponent(role)}; Path=/; SameSite=Lax; Max-Age=${SESSION_COOKIE_MAX_AGE}${secure}`;
}

function clearRoleCookie() {
  if (typeof document === "undefined") return;
  document.cookie = `${SESSION_ROLE_COOKIE}=; Path=/; SameSite=Lax; Max-Age=0`;
}

export function getAccessToken(): string | null {
  if (typeof window === "undefined") return null;
  return localStorage.getItem(TOKEN_STORAGE_KEY);
}

export function getRole(): string | null {
  if (typeof window === "undefined") return null;
  return localStorage.getItem(ROLE_STORAGE_KEY);
}

export function setSession(token: string, role?: string): void {
  if (typeof window === "undefined") return;
  localStorage.setItem(TOKEN_STORAGE_KEY, token);
  const resolvedRole = role || localStorage.getItem(ROLE_STORAGE_KEY) || "user";
  localStorage.setItem(ROLE_STORAGE_KEY, resolvedRole);
  setRoleCookie(resolvedRole);
}

export function clearSession(): void {
  if (typeof window === "undefined") return;
  localStorage.removeItem(TOKEN_STORAGE_KEY);
  localStorage.removeItem(ROLE_STORAGE_KEY);
  clearRoleCookie();
}
