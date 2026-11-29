import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { DataSettings } from "./DataSettings";

const mocks = vi.hoisted(() => ({
  openDataDir: vi.fn(),
  exportData: vi.fn(),
  exportDiagnostics: vi.fn(),
}));

vi.mock("../../../bindings/github.com/lxqddd/ATeam/internal/api/dataservice", () => ({
  OpenDataDir: mocks.openDataDir,
  ExportData: mocks.exportData,
  ExportDiagnostics: mocks.exportDiagnostics,
}));

beforeEach(() => {
  vi.clearAllMocks();
  mocks.openDataDir.mockResolvedValue(undefined);
  mocks.exportData.mockResolvedValue("/tmp/ateam-export.zip");
  mocks.exportDiagnostics.mockResolvedValue("/tmp/ateam-diagnostics.zip");
});

describe("DataSettings", () => {
  it("opens the data directory and exports archives", async () => {
    const user = userEvent.setup();
    render(<DataSettings />);

    await user.click(screen.getByRole("button", { name: /打开数据目录/ }));
    expect(mocks.openDataDir).toHaveBeenCalled();

    await user.click(screen.getByRole("button", { name: /导出全部数据/ }));
    expect(mocks.exportData).toHaveBeenCalled();
    expect(
      await screen.findByText(/已导出到 \/tmp\/ateam-export\.zip/),
    ).toBeInTheDocument();

    await user.click(screen.getByRole("button", { name: /导出诊断包/ }));
    expect(mocks.exportDiagnostics).toHaveBeenCalled();
    expect(
      await screen.findByText(/已导出到 \/tmp\/ateam-diagnostics\.zip/),
    ).toBeInTheDocument();
  });

  it("shows export errors", async () => {
    mocks.exportData.mockRejectedValue(new Error("disk full"));
    const user = userEvent.setup();
    render(<DataSettings />);

    await user.click(screen.getByRole("button", { name: /导出全部数据/ }));
    expect(await screen.findByText("disk full")).toBeInTheDocument();
  });
});
