"use client";

import { Moon, Sun } from "lucide-react";
import { useEffect, useSyncExternalStore } from "react";

const STORAGE_KEY = "krakit-theme";
const LIGHT_THEME = "krakit-light";
const DARK_THEME = "krakit-dark";

const listeners = new Set<() => void>();

function emitThemeChange() {
  for (const listener of listeners) {
    listener();
  }
}

function subscribeTheme(callback: () => void) {
  listeners.add(callback);
  const onStorage = (e: StorageEvent) => {
    if (e.key === STORAGE_KEY) callback();
  };
  window.addEventListener("storage", onStorage);
  return () => {
    listeners.delete(callback);
    window.removeEventListener("storage", onStorage);
  };
}

function getThemeSnapshot(): string {
  try {
    return localStorage.getItem(STORAGE_KEY) === LIGHT_THEME
      ? LIGHT_THEME
      : DARK_THEME;
  } catch {
    return DARK_THEME;
  }
}

function getServerSnapshot(): string {
  return DARK_THEME;
}

export default function ThemeToggle({ className = "" }: { className?: string }) {
  const theme = useSyncExternalStore(
    subscribeTheme,
    getThemeSnapshot,
    getServerSnapshot
  );
  const isLight = theme === LIGHT_THEME;

  useEffect(() => {
    document.documentElement.setAttribute("data-theme", theme);
  }, [theme]);

  const handleToggle = () => {
    const nextTheme = isLight ? DARK_THEME : LIGHT_THEME;
    try {
      localStorage.setItem(STORAGE_KEY, nextTheme);
    } catch {
      // Ignore privacy-mode storage errors.
    }
    document.documentElement.setAttribute("data-theme", nextTheme);
    emitThemeChange();
  };

  return (
    <label
      className={`swap swap-rotate btn btn-ghost btn-circle btn-sm ${className}`}
      title={isLight ? "Ganti ke tema gelap" : "Ganti ke tema terang"}
    >
      <input
        type="checkbox"
        className="theme-controller"
        value={LIGHT_THEME}
        checked={isLight}
        onChange={handleToggle}
        aria-label="Ganti tema tampilan"
      />
      <Sun className="swap-on size-4 text-warning" />
      <Moon className="swap-off size-4 text-base-content/80" />
    </label>
  );
}
