import { fireEvent, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { BackgroundSetting } from "./BackgroundSetting";

const mocks = vi.hoisted(() => ({
  pickBackground: vi.fn(),
  setBackgroundPreset: vi.fn(),
  clearBackground: vi.fn(),
  saveBackgroundStyle: vi.fn(),
  applyBackground: vi.fn(),
}));

vi.mock("../../lib/api", () => ({
  pickBackground: mocks.pickBackground,
  setBackgroundPreset: mocks.setBackgroundPreset,
  clearBackground: mocks.clearBackground,
  saveBackgroundStyle: mocks.saveBackgroundStyle,
}));

vi.mock("../../lib/background", () => ({
  applyBackground: mocks.applyBackground,
}));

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
  mocks.setBackgroundPreset.mockResolvedValue({
    path: "/backgrounds/preset-mist.svg",
    dim: 0.35,
    blur: 8,
  });
  mocks.clearBackground.mockResolvedValue({ path: "", dim: 0.35, blur: 8 });
  mocks.saveBackgroundStyle.mockResolvedValue({
    path: "/backgrounds/preset-mist.svg",
    dim: 0.5,
    blur: 8,
  });
});

describe("BackgroundSetting", () => {
  it("applies a preset background", async () => {
    const user = userEvent.setup();
    render(<BackgroundSetting settings={settings} />);

    await user.click(screen.getByRole("button", { name: /薄雾/ }));

    expect(mocks.setBackgroundPreset).toHaveBeenCalledWith(
      "/backgrounds/preset-mist.svg",
    );
    expect(mocks.applyBackground).toHaveBeenCalledWith({
      path: "/backgrounds/preset-mist.svg",
      dim: 0.35,
      blur: 8,
    });
  });

  it("clears the background", async () => {
    const user = userEvent.setup();
    render(
      <BackgroundSetting
        settings={{ ...settings, backgroundPath: "/backgrounds/preset-ink.svg" }}
      />,
    );

    await user.click(screen.getByRole("button", { name: /清除背景/ }));
    expect(mocks.clearBackground).toHaveBeenCalled();
  });

  it("saves dim changes", () => {
    render(
      <BackgroundSetting
        settings={{ ...settings, backgroundPath: "/backgrounds/preset-ink.svg" }}
      />,
    );
    const sliders = screen.getAllByRole("slider");
    fireEvent.change(sliders[0], { target: { value: "50" } });
    fireEvent.pointerUp(sliders[0]);

    expect(mocks.saveBackgroundStyle).toHaveBeenCalledWith(0.5, 8);
  });
});
