"use client";

import { useEffect, useRef, type ChangeEvent } from "react";

const themeCookie = "hidropedia-theme";
const themeOptions = [
  { value: "system", label: "Sistem" },
  { value: "light", label: "Terang" },
  { value: "dark", label: "Gelap" },
] as const;

type ThemePreference = (typeof themeOptions)[number]["value"];
type ResolvedTheme = Exclude<ThemePreference, "system">;

function getSavedPreference(): ThemePreference {
  const cookiePrefix = `${themeCookie}=`;
  const value = document.cookie
    .split(";")
    .map((cookie) => cookie.trim())
    .find((cookie) => cookie.startsWith(cookiePrefix))
    ?.slice(cookiePrefix.length);

  return themeOptions.find((option) => option.value === value)?.value ?? "system";
}

function applyTheme(preference: ThemePreference): void {
  const resolvedTheme: ResolvedTheme =
    preference === "system"
      ? window.matchMedia("(prefers-color-scheme: dark)").matches
        ? "dark"
        : "light"
      : preference;

  document.documentElement.dataset.theme = resolvedTheme;
  document.documentElement.style.colorScheme = resolvedTheme;
}

function savePreference(preference: ThemePreference): void {
  const secure = window.location.protocol === "https:" ? "; Secure" : "";
  document.cookie = `${themeCookie}=${preference}; Path=/; Max-Age=31536000; SameSite=Lax${secure}`;
}

export function ThemeToggle() {
  const selectRef = useRef<HTMLSelectElement>(null);
  const preferenceRef = useRef<ThemePreference>("system");

  useEffect(() => {
    const savedPreference = getSavedPreference();
    preferenceRef.current = savedPreference;
    if (selectRef.current) selectRef.current.value = savedPreference;
    applyTheme(savedPreference);
  }, []);

  useEffect(() => {
    const mediaQuery = window.matchMedia("(prefers-color-scheme: dark)");
    const syncSystemTheme = () => {
      if (preferenceRef.current === "system") applyTheme("system");
    };
    mediaQuery.addEventListener("change", syncSystemTheme);

    return () => mediaQuery.removeEventListener("change", syncSystemTheme);
  }, []);

  function handleChange(event: ChangeEvent<HTMLSelectElement>) {
    const nextPreference =
      themeOptions.find((option) => option.value === event.currentTarget.value)
        ?.value ?? "system";

    preferenceRef.current = nextPreference;
    savePreference(nextPreference);
    applyTheme(nextPreference);
  }

  return (
    <label className="relative inline-flex shrink-0 items-center">
      <span className="sr-only">Pilih tema tampilan</span>
      <select
        aria-label="Pilih tema tampilan"
        className="h-10 w-[84px] cursor-pointer appearance-none rounded-input border border-border bg-surface pl-2 pr-7 text-xs font-semibold text-foreground outline-none transition-colors hover:border-primary focus-visible:outline-3 focus-visible:outline-accent dark:border-dark-border dark:bg-dark-surface dark:text-dark-foreground dark:hover:border-dark-primary"
        defaultValue="system"
        onChange={handleChange}
        ref={selectRef}
      >
        {themeOptions.map((option) => (
          <option key={option.value} value={option.value}>
            {option.label}
          </option>
        ))}
      </select>
      <svg
        aria-hidden="true"
        className="pointer-events-none absolute right-2 size-3.5 text-foreground-muted dark:text-dark-foreground-muted"
        fill="none"
        viewBox="0 0 16 16"
      >
        <path
          d="m4 6 4 4 4-4"
          stroke="currentColor"
          strokeLinecap="round"
          strokeLinejoin="round"
          strokeWidth="1.5"
        />
      </svg>
    </label>
  );
}
