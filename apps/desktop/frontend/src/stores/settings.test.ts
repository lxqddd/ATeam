import { beforeEach, describe, expect, it, vi } from "vitest";

const mocks = vi.hoisted(() => ({
  loadSettings: vi.fn(),
  saveTheme: vi.fn(),
}));

vi.mock("../lib/api", () => ({
  loadSettings: mocks.loadSettings,
  saveTheme: mocks.saveTheme,
  saveLeadModel: vi.fn(),
}));

import { useSettingsStore } from "./settings";
import { useThemeStore } from "./theme";

const settings = {
  theme: "sunset",
  locale: "zh-CN",
  backgroundPath: "",
  leadModelId: "",
  dataDir: "/tmp/ateam",
  version: "0.1.0",
};

beforeEach(() => {
  localStorage.clear();
  document.documentElement.removeAttribute("data-theme");
  useThemeStore.getState().setPref("light");
  useSettingsStore.setState({ loaded: false, settings: null });
  mocks.loadSettings.mockReset();
  mocks.saveTheme.mockReset();
});

describe("settings store", () => {
  it("applies the theme loaded from the database", async () => {
    mocks.loadSettings.mockResolvedValue(settings);

    await useSettingsStore.getState().load();

    expect(useThemeStore.getState().pref).toBe("sunset");
    expect(document.documentElement.dataset.theme).toBe("sunset");
    expect(useSettingsStore.getState().settings?.theme).toBe("sunset");
  });

  it("persists theme changes through the binding", async () => {
    mocks.saveTheme.mockResolvedValue(undefined);

    await useSettingsStore.getState().setTheme("graphite");

    expect(mocks.saveTheme).toHaveBeenCalledWith("graphite");
    expect(useThemeStore.getState().pref).toBe("graphite");
    expect(document.documentElement.dataset.theme).toBe("graphite");
  });

  it("keeps the local theme when the binding is unavailable", async () => {
    mocks.loadSettings.mockRejectedValue(new Error("no wails runtime"));

    await useSettingsStore.getState().load();

    expect(useSettingsStore.getState().loaded).toBe(true);
    expect(useThemeStore.getState().pref).toBe("light");
  });
});
