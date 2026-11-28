import { create } from "zustand";

const STORAGE_KEY = "ateam.sidebar.collapsed";

type UiState = {
  panelCollapsed: boolean;
  togglePanel: () => void;
};

export const useUiStore = create<UiState>((set, get) => ({
  panelCollapsed: localStorage.getItem(STORAGE_KEY) === "1",
  togglePanel: () => {
    const next = !get().panelCollapsed;
    localStorage.setItem(STORAGE_KEY, next ? "1" : "0");
    set({ panelCollapsed: next });
  },
}));
