import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { AboutSettings } from "./AboutSettings";
import { useSettingsStore } from "../../stores/settings";

const mocks = vi.hoisted(() => ({
  openDataDir: vi.fn(),
}));

vi.mock("../../../bindings/github.com/lxqddd/ATeam/internal/api/dataservice", () => ({
  OpenDataDir: mocks.openDataDir,
}));

beforeEach(() => {
  vi.clearAllMocks();
  mocks.openDataDir.mockResolvedValue(undefined);
  useSettingsStore.setState({
    loaded: true,
    settings: {
      theme: "light",
      locale: "zh-CN",
      backgroundPath: "",
      backgroundDim: 0.35,
      backgroundBlur: 8,
      leadModelId: "",
      dataDir: "/Users/me/Library/Application Support/ATeam",
      version: "0.1.0",
    },
  });
});

describe("AboutSettings", () => {
  it("shows the version, data folder, license and acknowledgements", () => {
    render(<AboutSettings />);

    expect(screen.getByText("0.1.0")).toBeInTheDocument();
    expect(
      screen.getByText("/Users/me/Library/Application Support/ATeam"),
    ).toBeInTheDocument();
    expect(screen.getByText("Apache-2.0")).toBeInTheDocument();
    expect(screen.getByText(/badlogic\/pi-mono/)).toBeInTheDocument();
    expect(screen.getByText(/Cookieboty\/nomi-ai/)).toBeInTheDocument();
  });

  it("opens the data folder", async () => {
    const user = userEvent.setup();
    render(<AboutSettings />);

    await user.click(screen.getByRole("button", { name: "打开数据目录" }));
    expect(mocks.openDataDir).toHaveBeenCalled();
  });
});
