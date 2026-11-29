import { create } from "zustand";
import { isValidPref, type ThemePref } from "../lib/theme";
import {
  clearBackground,
  loadSettings,
  pickBackground,
  saveBackgroundStyle,
  saveLeadModel,
  saveLocale,
  saveTheme,
  setBackgroundPreset,
  type AppSettings,
} from "../lib/api";
import { applyBackground } from "../lib/background";
import { isLocale, storeLocale, type Locale } from "../lib/i18n";
import { useThemeStore } from "./theme";

type SettingsState = {
  loaded: boolean;
  settings: AppSettings | null;
  load: () => Promise<void>;
  setTheme: (pref: ThemePref) => Promise<void>;
  setLocale: (locale: Locale) => Promise<void>;
  setLeadModel: (modelID: string) => Promise<void>;
  chooseBackground: () => Promise<void>;
  useBackgroundPreset: (path: string) => Promise<void>;
  removeBackground: () => Promise<void>;
  updateBackgroundStyle: (dim: number, blur: number) => Promise<void>;
  saveBackgroundState: (background: {
    path: string;
    dim: number;
    blur: number;
  }) => void;
};

export const useSettingsStore = create<SettingsState>((set, get) => ({
  loaded: false,
  settings: null,
  load: async () => {
    try {
      const settings = await loadSettings();
      if (isValidPref(settings.theme)) {
        useThemeStore.getState().setPref(settings.theme);
      }
      if (isLocale(settings.locale)) {
        storeLocale(settings.locale);
      }
      applyBackground({
        path: settings.backgroundPath ?? "",
        dim: settings.backgroundDim ?? 0.35,
        blur: settings.backgroundBlur ?? 8,
      });
      set({ loaded: true, settings });
    } catch {
      // Browser preview has no Wails runtime; keep the localStorage theme.
      set({ loaded: true });
    }
  },
  setTheme: async (pref) => {
    useThemeStore.getState().setPref(pref);
    try {
      await saveTheme(pref);
    } catch {
      // Keep the local theme if the binding is unavailable.
    }
    set((state) => ({
      settings: state.settings ? { ...state.settings, theme: pref } : state.settings,
    }));
  },
  setLeadModel: async (modelID) => {
    await saveLeadModel(modelID);
    set((state) => ({
      settings: state.settings
        ? { ...state.settings, leadModelId: modelID }
        : state.settings,
    }));
  },
  setLocale: async (locale) => {
    storeLocale(locale);
    try {
      await saveLocale(locale);
    } catch {
      // Keep the local locale if the binding is unavailable.
    }
    set((state) => ({
      settings: state.settings
        ? { ...state.settings, locale }
        : state.settings,
    }));
  },
  chooseBackground: async () => {
    const background = await pickBackground();
    applyBackground(background);
    get().saveBackgroundState(background);
  },
  useBackgroundPreset: async (path) => {
    const background = await setBackgroundPreset(path);
    applyBackground(background);
    get().saveBackgroundState(background);
  },
  removeBackground: async () => {
    const background = await clearBackground();
    applyBackground(background);
    get().saveBackgroundState(background);
  },
  updateBackgroundStyle: async (dim, blur) => {
    const background = await saveBackgroundStyle(dim, blur);
    applyBackground(background);
    get().saveBackgroundState(background);
  },
  saveBackgroundState: (background) => {
    set((state) => ({
      settings: state.settings
        ? {
            ...state.settings,
            backgroundPath: background.path,
            backgroundDim: background.dim,
            backgroundBlur: background.blur,
          }
        : state.settings,
    }));
  },
}));
