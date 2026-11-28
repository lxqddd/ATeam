import { create } from "zustand";
import {
  isDark,
  isValidPref,
  resolveTheme,
  type ThemeId,
  type ThemePref,
} from "../lib/theme";

const STORAGE_KEY = "ateam.theme";

function systemPrefersDark(): boolean {
  return window.matchMedia?.("(prefers-color-scheme: dark)").matches ?? false;
}

function storedPref(): ThemePref {
  const raw = localStorage.getItem(STORAGE_KEY);
  return isValidPref(raw) ? raw : "light";
}

export function applyTheme(theme: ThemeId) {
  const root = document.documentElement;
  root.dataset.theme = theme;
  root.classList.toggle("dark", isDark(theme));
  root.style.colorScheme = isDark(theme) ? "dark" : "light";
}

type ThemeState = {
  pref: ThemePref;
  resolved: ThemeId;
  setPref: (pref: ThemePref) => void;
  syncSystem: () => void;
};

const initialPref = storedPref();

export const useThemeStore = create<ThemeState>((set, get) => ({
  pref: initialPref,
  resolved: resolveTheme(initialPref, systemPrefersDark()),
  setPref: (pref) => {
    localStorage.setItem(STORAGE_KEY, pref);
    const resolved = resolveTheme(pref, systemPrefersDark());
    applyTheme(resolved);
    set({ pref, resolved });
  },
  syncSystem: () => {
    if (get().pref !== "system") return;
    const resolved = resolveTheme("system", systemPrefersDark());
    applyTheme(resolved);
    set({ resolved });
  },
}));

export function initTheme() {
  applyTheme(useThemeStore.getState().resolved);
  const media = window.matchMedia?.("(prefers-color-scheme: dark)");
  media?.addEventListener("change", () => useThemeStore.getState().syncSystem());
}
