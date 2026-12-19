export const SESSION_ROLE_COOKIE = "krakit_role";

const LEGACY_TOKEN_STORAGE_KEY = "token";
const ROLE_STORAGE_KEY = "role";
const SESSION_COOKIE_MAX_AGE = 60 * 60 * 24 * 7; // 7 days

// Keep short-lived access tokens strictly in memory rather than localStorage
// to reduce XSS token exfiltration risk. Page reloads transparently re-mint
// access tokens via the HttpOnly refresh cookie.
let inMemoryAccessToken: string | null = null;

function safeLocalStorageGet(key: string): string | null {
  try {
    return typeof window !== "undefined" ? window.localStorage.getItem(key) : null;
  } catch {
    return null;
  }
}

function safeLocalStorageSet(key: string, value: string): void {
  try {
    if (typeof window !== "undefined") {
      window.localStorage.setItem(key, value);
    }
  } catch {
    // Ignore storage quota / privacy-mode errors.
  }
}

function safeLocalStorageRemove(key: string): void {
  try {
    if (typeof window !== "undefined") {
      window.localStorage.removeItem(key);
    }
  } catch {
    // Ignore storage errors.
  }
}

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
  return inMemoryAccessToken;
}

export function getRole(): string | null {
  return safeLocalStorageGet(ROLE_STORAGE_KEY);
}

export function setSession(token: string, role?: string): void {
  if (typeof window === "undefined") return;
  inMemoryAccessToken = token;
  safeLocalStorageRemove(LEGACY_TOKEN_STORAGE_KEY);
  const resolvedRole = role || safeLocalStorageGet(ROLE_STORAGE_KEY) || "user";
  safeLocalStorageSet(ROLE_STORAGE_KEY, resolvedRole);
  setRoleCookie(resolvedRole);
}

export function clearSession(): void {
  inMemoryAccessToken = null;
  if (typeof window === "undefined") return;
  safeLocalStorageRemove(LEGACY_TOKEN_STORAGE_KEY);
  safeLocalStorageRemove(ROLE_STORAGE_KEY);
  clearRoleCookie();
}
