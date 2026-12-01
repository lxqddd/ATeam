import { create } from "zustand";

const STORAGE_KEY = "ateam.sidebar.collapsed";
const TEAM_PANEL_STORAGE_KEY = "ateam.teamPanel.collapsed";

export type SetupDialog = "teams" | "conversation" | null;

export type RenameSignal = { id: string; title: string; version: number };

type UiState = {
  panelCollapsed: boolean;
  teamPanelCollapsed: boolean;
  setupDialog: SetupDialog;
  sidebarVersion: number;
  lastRename: RenameSignal | null;
  togglePanel: () => void;
  toggleTeamPanel: () => void;
  openSetupDialog: (dialog: SetupDialog) => void;
  closeSetupDialog: () => void;
  refreshSidebar: () => void;
  recordConversationRename: (id: string, title: string) => void;
};

export const useUiStore = create<UiState>((set, get) => ({
  panelCollapsed: localStorage.getItem(STORAGE_KEY) === "1",
  teamPanelCollapsed: localStorage.getItem(TEAM_PANEL_STORAGE_KEY) === "1",
  setupDialog: null,
  sidebarVersion: 0,
  lastRename: null,
  togglePanel: () => {
    const next = !get().panelCollapsed;
    localStorage.setItem(STORAGE_KEY, next ? "1" : "0");
    set({ panelCollapsed: next });
  },
  toggleTeamPanel: () => {
    const next = !get().teamPanelCollapsed;
    localStorage.setItem(TEAM_PANEL_STORAGE_KEY, next ? "1" : "0");
    set({ teamPanelCollapsed: next });
  },
  openSetupDialog: (dialog) => set({ setupDialog: dialog }),
  closeSetupDialog: () => set({ setupDialog: null }),
  refreshSidebar: () =>
    set((state) => ({ sidebarVersion: state.sidebarVersion + 1 })),
  recordConversationRename: (id, title) =>
    set((state) => ({
      lastRename: {
        id,
        title,
        version: (state.lastRename?.version ?? 0) + 1,
      },
    })),
}));
