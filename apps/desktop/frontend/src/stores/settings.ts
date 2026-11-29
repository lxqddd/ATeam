import { create } from "zustand";
import { isValidPref, type ThemePref } from "../lib/theme";
import {
  loadSettings,
  saveLeadModel,
  saveTheme,
  type AppSettings,
} from "../lib/api";
import { useThemeStore } from "./theme";

type SettingsState = {
  loaded: boolean;
  settings: AppSettings | null;
  load: () => Promise<void>;
  setTheme: (pref: ThemePref) => Promise<void>;
  setLeadModel: (modelID: string) => Promise<void>;
};

export const useSettingsStore = create<SettingsState>((set) => ({
  loaded: false,
  settings: null,
  load: async () => {
    try {
      const settings = await loadSettings();
      if (isValidPref(settings.theme)) {
        useThemeStore.getState().setPref(settings.theme);
      }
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
}));
