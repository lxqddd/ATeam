import {
  GetSettings,
  SetLeadModel,
  SetTheme,
} from "../../bindings/github.com/lxqddd/ATeam/internal/api/settingsservice";
import type { Settings } from "../../bindings/github.com/lxqddd/ATeam/internal/api/models";

export type AppSettings = Settings;

export function loadSettings(): Promise<Settings> {
  return GetSettings() as Promise<Settings>;
}

export async function saveTheme(pref: string): Promise<void> {
  await SetTheme(pref);
}

export async function saveLeadModel(modelID: string): Promise<void> {
  await SetLeadModel(modelID);
}
