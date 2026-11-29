import { beforeEach, describe, expect, it, vi } from "vitest";

const mocks = vi.hoisted(() => ({
  loadSettings: vi.fn(),
  saveLocale: vi.fn(),
  saveTheme: vi.fn(),
  saveLeadModel: vi.fn(),
  pickBackground: vi.fn(),
  setBackgroundPreset: vi.fn(),
  clearBackground: vi.fn(),
  saveBackgroundStyle: vi.fn(),
  applyBackground: vi.fn(),
}));

vi.mock("../lib/api", () => ({
  loadSettings: mocks.loadSettings,
  saveLocale: mocks.saveLocale,
  saveTheme: mocks.saveTheme,
  saveLeadModel: mocks.saveLeadModel,
  pickBackground: mocks.pickBackground,
  setBackgroundPreset: mocks.setBackgroundPreset,
  clearBackground: mocks.clearBackground,
  saveBackgroundStyle: mocks.saveBackgroundStyle,
}));

vi.mock("../lib/background", () => ({
  applyBackground: mocks.applyBackground,
}));

import { useSettingsStore } from "./settings";

const settings = {
  theme: "light",
  locale: "zh-CN",
  backgroundPath: "",
  backgroundDim: 0.35,
  backgroundBlur: 8,
  leadModelId: "model-1",
  dataDir: "/tmp/ateam",
  version: "0.1.0",
};

beforeEach(() => {
  vi.clearAllMocks();
  localStorage.clear();
  mocks.saveLocale.mockResolvedValue(undefined);
  mocks.loadSettings.mockResolvedValue(settings);
  useSettingsStore.setState({ loaded: false, settings: null });
});

describe("settings locale", () => {
  it("persists the selected locale", async () => {
    await useSettingsStore.getState().load();
    expect(localStorage.getItem("ateam.locale")).toBe("zh-CN");

    await useSettingsStore.getState().setLocale("en-US");

    expect(mocks.saveLocale).toHaveBeenCalledWith("en-US");
    expect(localStorage.getItem("ateam.locale")).toBe("en-US");
    expect(useSettingsStore.getState().settings?.locale).toBe("en-US");
  });
});
