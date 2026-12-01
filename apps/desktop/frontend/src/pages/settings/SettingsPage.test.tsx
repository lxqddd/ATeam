import { render, screen } from "@testing-library/react";
import { MemoryRouter } from "react-router-dom";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { SettingsPage } from "./SettingsPage";
import { useSettingsStore } from "../../stores/settings";

vi.mock("../../../bindings/github.com/lxqddd/ATeam/internal/api/providerservice", () => ({
  ListProviders: vi.fn().mockResolvedValue([]),
  ListModels: vi.fn().mockResolvedValue([]),
}));

vi.mock("../../../bindings/github.com/lxqddd/ATeam/internal/api/dataservice", () => ({
  OpenDataDir: vi.fn().mockResolvedValue(undefined),
  ExportData: vi.fn().mockResolvedValue(""),
  ExportDiagnostics: vi.fn().mockResolvedValue(""),
}));

function renderPage(entry = "/settings") {
  return render(
    <MemoryRouter initialEntries={[entry]}>
      <SettingsPage />
    </MemoryRouter>,
  );
}

beforeEach(() => {
  useSettingsStore.setState({
    loaded: true,
    settings: {
      theme: "light",
      locale: "zh-CN",
      backgroundPath: "",
      backgroundDim: 0.35,
      backgroundBlur: 8,
      leadModelId: "",
      dataDir: "/tmp/ateam-data",
      version: "0.1.0",
    },
  });
});

afterEach(() => {
  delete (Element.prototype as { scrollIntoView?: unknown }).scrollIntoView;
});

describe("SettingsPage", () => {
  it("renders a section target for every navigation entry", async () => {
    renderPage();

    for (const id of ["appearance", "lead", "data", "diagnostics", "about"]) {
      expect(document.getElementById(id)).toBeInTheDocument();
    }
    expect(await screen.findByText(/还没有供应商/)).toBeInTheDocument();
    expect(screen.getByText("Apache-2.0")).toBeInTheDocument();
  });

  it("scrolls to the section named in the hash", async () => {
    const scrollIntoView = vi.fn();
    Object.defineProperty(Element.prototype, "scrollIntoView", {
      configurable: true,
      value: scrollIntoView,
    });

    renderPage("/settings#about");

    expect(scrollIntoView).toHaveBeenCalledWith({
      block: "start",
      behavior: "smooth",
    });
    expect(scrollIntoView.mock.instances[0]).toBe(
      document.getElementById("about"),
    );
    expect(await screen.findByText(/还没有供应商/)).toBeInTheDocument();
  });
});
