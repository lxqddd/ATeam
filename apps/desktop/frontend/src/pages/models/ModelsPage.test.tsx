import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";

const mocks = vi.hoisted(() => ({
  listProviders: vi.fn(),
  listModels: vi.fn(),
  addPreset: vi.fn(),
  createProvider: vi.fn(),
  updateProvider: vi.fn(),
  deleteProvider: vi.fn(),
  saveModel: vi.fn(),
  deleteModel: vi.fn(),
  saveProviderKey: vi.fn(),
  deleteProviderKey: vi.fn(),
  testProvider: vi.fn(),
  fetchModels: vi.fn(),
  setProviderEnabled: vi.fn(),
  setModelEnabled: vi.fn(),
}));

vi.mock("../../../bindings/github.com/lxqddd/ATeam/internal/api/providerservice", () => ({
  ListProviders: mocks.listProviders,
  ListModels: mocks.listModels,
  AddPreset: mocks.addPreset,
  CreateProvider: mocks.createProvider,
  UpdateProvider: mocks.updateProvider,
  DeleteProvider: mocks.deleteProvider,
  SaveModel: mocks.saveModel,
  DeleteModel: mocks.deleteModel,
  SaveProviderKey: mocks.saveProviderKey,
  DeleteProviderKey: mocks.deleteProviderKey,
  TestProvider: mocks.testProvider,
  FetchModels: mocks.fetchModels,
  SetProviderEnabled: mocks.setProviderEnabled,
  SetModelEnabled: mocks.setModelEnabled,
}));

import { ModelsPage } from "./ModelsPage";

beforeEach(() => {
  vi.clearAllMocks();
  mocks.listProviders.mockResolvedValue([]);
  mocks.listModels.mockResolvedValue([]);
});

describe("ModelsPage", () => {
  it("shows the empty state and adds a preset", async () => {
    mocks.addPreset.mockResolvedValue({});
    const user = userEvent.setup();
    render(<ModelsPage />);

    expect(await screen.findByText("还没有供应商")).toBeInTheDocument();
    await user.click(screen.getByRole("button", { name: "添加供应商" }));
    await user.click(screen.getByRole("button", { name: "DeepSeek" }));

    expect(mocks.addPreset).toHaveBeenCalledWith("deepseek");
  });

  it("renders a provider and its models", async () => {
    mocks.listProviders.mockResolvedValue([
      {
        id: "p1",
        kind: "preset",
        providerKey: "deepseek",
        name: "DeepSeek",
        baseUrl: "https://api.deepseek.com",
        apiType: "openai-completions",
        envVar: "DEEPSEEK_API_KEY",
        enabled: true,
        createdAt: "2026-11-29T00:00:00Z",
        updatedAt: "2026-11-29T00:00:00Z",
      },
    ]);
    mocks.listModels.mockResolvedValue([
      {
        id: "m1",
        providerId: "p1",
        modelKey: "deepseek-chat",
        displayName: "DeepSeek Chat",
        contextWindow: 128000,
        maxTokens: 8192,
        reasoning: false,
        inputModalities: '["text"]',
        costJson: "{}",
        enabled: true,
      },
    ]);

    render(<ModelsPage />);

    expect(await screen.findByText("DeepSeek")).toBeInTheDocument();
    expect(await screen.findByText("deepseek-chat")).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "测试连通性" })).toBeEnabled();
  });
});
