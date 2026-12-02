import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";
import type { Model, Provider } from "../../../bindings/github.com/lxqddd/ATeam/internal/store/models";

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
  it("shows the empty state and adds a preset with its key", async () => {
    mocks.addPreset.mockResolvedValue({ id: "p1", providerKey: "deepseek" });
    mocks.saveProviderKey.mockResolvedValue(undefined);
    const user = userEvent.setup();
    render(<ModelsPage />);

    expect(await screen.findByText("还没有供应商")).toBeInTheDocument();
    await user.click(screen.getByRole("button", { name: "添加供应商" }));
    await user.click(screen.getByRole("button", { name: "DeepSeek" }));
    await user.type(
      screen.getByPlaceholderText("sk-..."),
      "sk-test",
    );
    await user.click(screen.getByRole("button", { name: "创建" }));

    expect(mocks.addPreset).toHaveBeenCalledWith("deepseek");
    expect(mocks.saveProviderKey).toHaveBeenCalledWith("p1", "sk-test");
    expect(
      await screen.findByText(/Key 已保存到本地配置文件/),
    ).toBeInTheDocument();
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

  it("fetches models before testing a provider without any", async () => {
    mocks.listProviders.mockResolvedValue([
      {
        id: "p1",
        kind: "preset",
        providerKey: "opencode-go",
        name: "OpenCode Go",
        baseUrl: "",
        apiType: "openai-completions",
        envVar: "OPENCODE_API_KEY",
        enabled: true,
        createdAt: "2026-11-29T00:00:00Z",
        updatedAt: "2026-11-29T00:00:00Z",
      },
    ]);
    mocks.listModels.mockResolvedValue([]);
    mocks.fetchModels.mockResolvedValue([
      {
        id: "m1",
        providerId: "p1",
        modelKey: "opencode-go-model",
        displayName: "OpenCode Go Model",
        contextWindow: 128000,
        maxTokens: 8192,
        reasoning: false,
        inputModalities: '["text"]',
        costJson: "{}",
        enabled: true,
      },
    ]);
    mocks.testProvider.mockResolvedValue({
      success: true,
      latencyMs: 12,
      model: "opencode-go-model",
      reply: "OK",
    });
    const user = userEvent.setup();
    render(<ModelsPage />);

    await screen.findByText("OpenCode Go");
    await user.click(screen.getByRole("button", { name: "测试连通性" }));

    expect(mocks.fetchModels).toHaveBeenCalledWith("p1");
    expect(mocks.testProvider).toHaveBeenCalledWith("p1");
    expect(
      await screen.findByText(/测试通过：opencode-go-model/),
    ).toBeInTheDocument();
  });

  it("saves an API key while adding a model", async () => {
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
    mocks.listModels.mockResolvedValue([]);
    mocks.saveModel.mockResolvedValue(undefined);
    mocks.saveProviderKey.mockResolvedValue(undefined);
    const user = userEvent.setup();
    render(<ModelsPage />);

    await screen.findByText("DeepSeek");
    await user.click(screen.getByRole("button", { name: "添加模型" }));
    await user.type(screen.getByPlaceholderText("qwen-max"), "deepseek-chat");
    await user.type(screen.getByPlaceholderText("sk-..."), "sk-model");
    await user.click(screen.getByRole("button", { name: "保存" }));

    expect(mocks.saveModel).toHaveBeenCalled();
    expect(mocks.saveProviderKey).toHaveBeenCalledWith("p1", "sk-model");
  });
});

function providerFixture(overrides: Partial<Provider> = {}): Provider {
  return {
    id: "p1",
    kind: "preset",
    providerKey: "deepseek",
    name: "DeepSeek",
    baseUrl: "https://api.deepseek.com",
    apiType: "openai-completions",
    envVar: "DEEPSEEK_API_KEY",
    enabled: true,
    createdAt: "",
    updatedAt: "",
    ...overrides,
  };
}

function modelFixture(overrides: Partial<Model> = {}): Model {
  return {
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
    source: "",
    ...overrides,
  };
}

async function waitEnabled(name: string) {
  await waitFor(() =>
    expect(screen.getByRole("button", { name })).toBeEnabled(),
  );
}

describe("ModelsPage provider actions", () => {
  beforeEach(() => {
    mocks.listProviders.mockResolvedValue([providerFixture()]);
    mocks.listModels.mockResolvedValue([modelFixture()]);
  });

  it("edits a provider", async () => {
    mocks.updateProvider.mockResolvedValue(undefined);
    const user = userEvent.setup();
    render(<ModelsPage />);

    await user.click(await screen.findByRole("button", { name: "编辑供应商" }));
    const name = screen.getByDisplayValue("DeepSeek");
    await user.clear(name);
    await user.type(name, "DeepSeek 2");
    await user.click(screen.getByRole("button", { name: "保存" }));

    await waitFor(() =>
      expect(mocks.updateProvider).toHaveBeenCalledWith(
        "p1",
        expect.objectContaining({ name: "DeepSeek 2" }),
      ),
    );
  });

  it("updates an existing provider key", async () => {
    mocks.saveProviderKey.mockResolvedValue(undefined);
    const user = userEvent.setup();
    render(<ModelsPage />);

    await user.click(await screen.findByRole("button", { name: "设置 Key" }));
    await user.type(screen.getByLabelText("API Key"), "sk-x");
    await user.click(screen.getByRole("button", { name: "保存" }));

    expect(mocks.saveProviderKey).toHaveBeenCalledWith("p1", "sk-x");
    expect(
      await screen.findByText(/Key 已保存到本地配置文件/),
    ).toBeInTheDocument();
  });

  it("fetches models, toggles provider and model, and deletes them", async () => {
    mocks.listModels.mockResolvedValue([modelFixture({ enabled: false })]);
    mocks.fetchModels.mockResolvedValue(undefined);
    mocks.setProviderEnabled.mockResolvedValue(undefined);
    mocks.setModelEnabled.mockResolvedValue(undefined);
    mocks.deleteModel.mockResolvedValue(undefined);
    mocks.deleteProvider.mockResolvedValue(undefined);
    const user = userEvent.setup();
    render(<ModelsPage />);

    await user.click(await screen.findByRole("button", { name: "拉取模型" }));
    expect(mocks.fetchModels).toHaveBeenCalledWith("p1");

    await waitEnabled("停用");
    await user.click(screen.getByRole("button", { name: "停用" }));
    expect(mocks.setProviderEnabled).toHaveBeenCalledWith("p1", false);

    await waitEnabled("启用");
    await user.click(screen.getByRole("button", { name: "启用" }));
    expect(mocks.setModelEnabled).toHaveBeenCalledWith("m1", true);

    await waitEnabled("删除模型 deepseek-chat");
    await user.click(
      screen.getByRole("button", { name: "删除模型 deepseek-chat" }),
    );
    expect(mocks.deleteModel).toHaveBeenCalledWith("m1");

    await waitEnabled("删除供应商");
    await user.click(screen.getByRole("button", { name: "删除供应商" }));
    expect(mocks.deleteProvider).toHaveBeenCalledWith("p1");
  });
});
