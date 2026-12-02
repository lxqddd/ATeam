import { beforeEach, describe, expect, it, vi } from "vitest";

const mocks = vi.hoisted(() => ({
  getSettings: vi.fn(),
  setLeadModel: vi.fn(),
  setLocale: vi.fn(),
  setTheme: vi.fn(),
  pickBackground: vi.fn(),
  setPreset: vi.fn(),
  clearBackground: vi.fn(),
  setBackgroundStyle: vi.fn(),
}));

vi.mock(
  "../../bindings/github.com/lxqddd/ATeam/internal/api/settingsservice",
  () => ({
    GetSettings: mocks.getSettings,
    SetLeadModel: mocks.setLeadModel,
    SetLocale: mocks.setLocale,
    SetTheme: mocks.setTheme,
  }),
);

vi.mock(
  "../../bindings/github.com/lxqddd/ATeam/internal/api/backgroundservice",
  () => ({
    PickBackground: mocks.pickBackground,
    SetPreset: mocks.setPreset,
    ClearBackground: mocks.clearBackground,
    SetBackgroundStyle: mocks.setBackgroundStyle,
  }),
);

import {
  clearBackground,
  loadSettings,
  pickBackground,
  saveBackgroundStyle,
  saveLeadModel,
  saveLocale,
  saveTheme,
  setBackgroundPreset,
} from "./api";

beforeEach(() => {
  vi.clearAllMocks();
});

describe("api", () => {
  it("loads settings through the binding", async () => {
    const settings = { theme: "ink", locale: "zh-CN" };
    mocks.getSettings.mockResolvedValue(settings);

    await expect(loadSettings()).resolves.toBe(settings);
    expect(mocks.getSettings).toHaveBeenCalledTimes(1);
  });

  it("forwards settings mutations", async () => {
    mocks.setTheme.mockResolvedValue(undefined);
    mocks.setLocale.mockResolvedValue(undefined);
    mocks.setLeadModel.mockResolvedValue(undefined);

    await saveTheme("ink");
    await saveLocale("en-US");
    await saveLeadModel("m1");

    expect(mocks.setTheme).toHaveBeenCalledWith("ink");
    expect(mocks.setLocale).toHaveBeenCalledWith("en-US");
    expect(mocks.setLeadModel).toHaveBeenCalledWith("m1");
  });

  it("forwards background actions", async () => {
    const state = { path: "/media/backgrounds/x.png", dim: 0.2, blur: 4 };
    mocks.pickBackground.mockResolvedValue(state);
    mocks.setPreset.mockResolvedValue(state);
    mocks.clearBackground.mockResolvedValue(state);
    mocks.setBackgroundStyle.mockResolvedValue(state);

    await expect(pickBackground()).resolves.toBe(state);
    await expect(setBackgroundPreset("/backgrounds/preset-mist.svg")).resolves.toBe(
      state,
    );
    await expect(clearBackground()).resolves.toBe(state);
    await expect(saveBackgroundStyle(0.2, 4)).resolves.toBe(state);

    expect(mocks.pickBackground).toHaveBeenCalledTimes(1);
    expect(mocks.setPreset).toHaveBeenCalledWith(
      "/backgrounds/preset-mist.svg",
    );
    expect(mocks.clearBackground).toHaveBeenCalledTimes(1);
    expect(mocks.setBackgroundStyle).toHaveBeenCalledWith(0.2, 4);
  });
});
