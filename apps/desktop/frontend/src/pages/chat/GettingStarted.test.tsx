import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { MemoryRouter } from "react-router-dom";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { GettingStarted } from "./GettingStarted";
import { useUiStore } from "../../stores/ui";

const mocks = vi.hoisted(() => ({
  listProviders: vi.fn(),
  listAgents: vi.fn(),
  listTeams: vi.fn(),
  listConversations: vi.fn(),
}));

vi.mock("../../../bindings/github.com/lxqddd/ATeam/internal/api/providerservice", () => ({
  ListProviders: mocks.listProviders,
}));
vi.mock("../../../bindings/github.com/lxqddd/ATeam/internal/api/agentservice", () => ({
  ListAgents: mocks.listAgents,
}));
vi.mock("../../../bindings/github.com/lxqddd/ATeam/internal/api/teamservice", () => ({
  ListTeams: mocks.listTeams,
}));
vi.mock("../../../bindings/github.com/lxqddd/ATeam/internal/api/conversationservice", () => ({
  ListConversations: mocks.listConversations,
}));

beforeEach(() => {
  vi.clearAllMocks();
  useUiStore.setState({ sidebarVersion: 0 });
  mocks.listProviders.mockResolvedValue([{ id: "p1", enabled: true }]);
  mocks.listAgents.mockResolvedValue([{ id: "a" }]);
  mocks.listTeams.mockResolvedValue([
    {
      id: "t1",
      name: "Team",
      memberIds: ["a"],
      isSystem: false,
      createdAt: "",
      updatedAt: "",
    },
  ]);
  mocks.listConversations.mockResolvedValue([{ id: "c1" }]);
});

function renderGuide() {
  const onOpenTeams = vi.fn();
  const onOpenConversation = vi.fn();
  render(
    <MemoryRouter>
      <GettingStarted
        onOpenTeams={onOpenTeams}
        onOpenConversation={onOpenConversation}
      />
    </MemoryRouter>,
  );
  return { onOpenTeams, onOpenConversation };
}

describe("GettingStarted", () => {
  it("shows the ready state when all four steps are done", async () => {
    renderGuide();
    expect(
      await screen.findByText("开始一段团队对话"),
    ).toBeInTheDocument();
    expect(screen.queryByText(/进度/)).not.toBeInTheDocument();
  });

  it("shows progress and opens setup dialogs", async () => {
    mocks.listProviders.mockResolvedValue([]);
    const user = userEvent.setup();
    const { onOpenTeams, onOpenConversation } = renderGuide();

    expect(await screen.findByText(/进度 3\/4/)).toBeInTheDocument();
    expect(screen.getByText("配置模型供应商")).toBeInTheDocument();

    await user.click(screen.getByRole("button", { name: /创建会话/ }));
    expect(onOpenConversation).toHaveBeenCalled();
    await user.click(screen.getByRole("button", { name: /组建团队/ }));
    expect(onOpenTeams).toHaveBeenCalled();
  });
});
