import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { DiagnosticsSettings } from "./DiagnosticsSettings";

const mocks = vi.hoisted(() => ({
  exportDiagnostics: vi.fn(),
}));

vi.mock("../../../bindings/github.com/lxqddd/ATeam/internal/api/dataservice", () => ({
  ExportDiagnostics: mocks.exportDiagnostics,
}));

beforeEach(() => {
  vi.clearAllMocks();
  mocks.exportDiagnostics.mockResolvedValue("/tmp/ateam-diagnostics.zip");
});

describe("DiagnosticsSettings", () => {
  it("exports a diagnostics bundle", async () => {
    const user = userEvent.setup();
    render(<DiagnosticsSettings />);

    await user.click(screen.getByRole("button", { name: /导出诊断包/ }));
    expect(mocks.exportDiagnostics).toHaveBeenCalled();
    expect(
      await screen.findByText(/已导出到 \/tmp\/ateam-diagnostics\.zip/),
    ).toBeInTheDocument();
  });

  it("shows export errors", async () => {
    mocks.exportDiagnostics.mockRejectedValue(new Error("disk full"));
    const user = userEvent.setup();
    render(<DiagnosticsSettings />);

    await user.click(screen.getByRole("button", { name: /导出诊断包/ }));
    expect(await screen.findByText("disk full")).toBeInTheDocument();
  });
});
