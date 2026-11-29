import {
  GetSettings,
  SetLeadModel,
  SetLocale,
  SetTheme,
} from "../../bindings/github.com/lxqddd/ATeam/internal/api/settingsservice";
import * as BackgroundService from "../../bindings/github.com/lxqddd/ATeam/internal/api/backgroundservice";
import type { Settings } from "../../bindings/github.com/lxqddd/ATeam/internal/api/models";
import type { BackgroundState } from "./background";

export type AppSettings = Settings;

export function loadSettings(): Promise<Settings> {
  return GetSettings() as Promise<Settings>;
}

export async function saveTheme(pref: string): Promise<void> {
  await SetTheme(pref);
}

export async function saveLocale(locale: string): Promise<void> {
  await SetLocale(locale);
}

export async function saveLeadModel(modelID: string): Promise<void> {
  await SetLeadModel(modelID);
}

export async function pickBackground(): Promise<BackgroundState> {
  return BackgroundService.PickBackground();
}

export async function setBackgroundPreset(
  path: string,
): Promise<BackgroundState> {
  return BackgroundService.SetPreset(path);
}

export async function clearBackground(): Promise<BackgroundState> {
  return BackgroundService.ClearBackground();
}

export async function saveBackgroundStyle(
  dim: number,
  blur: number,
): Promise<BackgroundState> {
  return BackgroundService.SetBackgroundStyle(dim, blur);
}
