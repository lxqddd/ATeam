import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { MemoryRouter } from "react-router-dom";
import { beforeEach, describe, expect, it, vi } from "vitest";

const mocks = vi.hoisted(() => ({
  listAgents: vi.fn(),
  createAgent: vi.fn(),
  updateAgent: vi.fn(),
  deleteAgent: vi.fn(),
  duplicateAgent: vi.fn(),
  setAgentEnabled: vi.fn(),
  pickAvatar: vi.fn(),
  clearAvatar: vi.fn(),
  listProviders: vi.fn(),
  listModels: vi.fn(),
}));

vi.mock("../../../bindings/github.com/lxqddd/ATeam/internal/api/agentservice", () => ({
  ListAgents: mocks.listAgents,
  CreateAgent: mocks.createAgent,
  UpdateAgent: mocks.updateAgent,
  DeleteAgent: mocks.deleteAgent,
  DuplicateAgent: mocks.duplicateAgent,
  SetAgentEnabled: mocks.setAgentEnabled,
  PickAvatar: mocks.pickAvatar,
  ClearAvatar: mocks.clearAvatar,
}));

vi.mock("../../../bindings/github.com/lxqddd/ATeam/internal/api/providerservice", () => ({
  ListProviders: mocks.listProviders,
  ListModels: mocks.listModels,
}));

import { AgentsPage } from "./AgentsPage";

function renderPage() {
  return render(
    <MemoryRouter>
      <AgentsPage />
    </MemoryRouter>,
  );
}

const agent = {
  id: "a1",
  name: "架构师",
  avatarPath: "",
  role: "架构",
  description: "",
  systemPrompt: "",
  modelId: "",
  thinkingLevel: "off",
  toolsLevel: "none",
  enabled: true,
  isSystem: false,
  createdAt: "",
  updatedAt: "",
};

beforeEach(() => {
  vi.clearAllMocks();
  mocks.listAgents.mockResolvedValue([]);
  mocks.listProviders.mockResolvedValue([]);
  mocks.listModels.mockResolvedValue([]);
});

describe("AgentsPage", () => {
  it("creates an agent from the empty state", async () => {
    mocks.createAgent.mockResolvedValue({ id: "a1", name: "架构师" });
    const user = userEvent.setup();
    renderPage();

    expect(await screen.findByText("还没有 Agent")).toBeInTheDocument();
    await user.click(screen.getByRole("button", { name: "新建 Agent" }));
    await user.type(screen.getByLabelText("名字"), "架构师");
    await user.click(screen.getByRole("button", { name: "保存" }));

    expect(mocks.createAgent).toHaveBeenCalledWith(
      expect.objectContaining({
        name: "架构师",
        enabled: true,
        thinkingLevel: "off",
        toolsLevel: "none",
      }),
    );
  });

  it("renders an agent card with its model", async () => {
    mocks.listAgents.mockResolvedValue([
      {
        id: "a1",
        name: "架构师",
        avatarPath: "",
        role: "架构",
        description: "负责架构设计",
        systemPrompt: "You are an architect.",
        modelId: "m1",
        thinkingLevel: "medium",
        toolsLevel: "readonly",
        enabled: true,
        isSystem: false,
        createdAt: "2026-11-29T00:00:00Z",
        updatedAt: "2026-11-29T00:00:00Z",
      },
    ]);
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

    renderPage();

    expect(await screen.findByText("架构师")).toBeInTheDocument();
    expect(await screen.findByText("DeepSeek Chat")).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "编辑 Agent" })).toBeInTheDocument();
  });

  it("duplicates an agent and shows the notice", async () => {
    mocks.listAgents.mockResolvedValue([agent]);
    mocks.duplicateAgent.mockResolvedValue(undefined);
    const user = userEvent.setup();
    renderPage();

    await user.click(await screen.findByRole("button", { name: "复制 Agent" }));

    expect(mocks.duplicateAgent).toHaveBeenCalledWith("a1");
    expect(await screen.findByText("已复制 Agent")).toBeInTheDocument();
  });

  it("toggles and deletes agents", async () => {
    mocks.listAgents.mockResolvedValue([agent]);
    mocks.setAgentEnabled.mockResolvedValue(undefined);
    mocks.deleteAgent.mockResolvedValue(undefined);
    const user = userEvent.setup();
    renderPage();

    await user.click(await screen.findByRole("button", { name: "停用" }));
    expect(mocks.setAgentEnabled).toHaveBeenCalledWith("a1", false);

    await user.click(screen.getByRole("button", { name: "删除 Agent" }));
    expect(mocks.deleteAgent).toHaveBeenCalledWith("a1");
  });

  it("edits an existing agent", async () => {
    mocks.listAgents.mockResolvedValue([agent]);
    mocks.updateAgent.mockResolvedValue(undefined);
    const user = userEvent.setup();
    renderPage();

    await user.click(await screen.findByRole("button", { name: "编辑 Agent" }));
    expect(screen.getByText("编辑 架构师")).toBeInTheDocument();
    await user.click(screen.getByRole("button", { name: "保存" }));

    await waitFor(() =>
      expect(mocks.updateAgent).toHaveBeenCalledWith(
        "a1",
        expect.objectContaining({ name: "架构师" }),
      ),
    );
  });

  it("shows load errors", async () => {
    mocks.listAgents.mockRejectedValue(new Error("load failed"));
    renderPage();
    expect(await screen.findByText("load failed")).toBeInTheDocument();
  });
});
