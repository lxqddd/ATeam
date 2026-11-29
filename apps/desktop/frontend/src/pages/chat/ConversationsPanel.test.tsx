import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { MemoryRouter, Route, Routes } from "react-router-dom";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { ConversationsPanel } from "./ConversationsPanel";
import { useUiStore } from "../../stores/ui";

const mocks = vi.hoisted(() => ({
  listConversations: vi.fn(),
  setArchived: vi.fn(),
  deleteConversation: vi.fn(),
  listTeams: vi.fn(),
}));

vi.mock("../../../bindings/github.com/lxqddd/ATeam/internal/api/conversationservice", () => ({
  ListConversations: mocks.listConversations,
  SetConversationArchived: mocks.setArchived,
  DeleteConversation: mocks.deleteConversation,
}));

vi.mock("../../../bindings/github.com/lxqddd/ATeam/internal/api/teamservice", () => ({
  ListTeams: mocks.listTeams,
}));

vi.mock("../../lib/events", () => ({
  onMessageCreated: () => () => {},
}));

function conversation(id: string, title: string, unread: number, archived = false) {
  return {
    id,
    teamId: "t1",
    title,
    workspacePath: "",
    archived,
    lastReadSeq: 0,
    unread,
    createdAt: "2026-11-29T00:00:00Z",
    updatedAt: new Date().toISOString(),
  };
}

function renderPanel() {
  return render(
    <MemoryRouter initialEntries={["/chat/c1"]}>
      <Routes>
        <Route path="/chat/:conversationId" element={<ConversationsPanel />} />
      </Routes>
    </MemoryRouter>,
  );
}

beforeEach(() => {
  vi.clearAllMocks();
  useUiStore.setState({ setupDialog: null, sidebarVersion: 0 });
  mocks.listConversations.mockResolvedValue([
    conversation("c1", "登录流程设计", 3),
    conversation("c2", "旧会话", 0, true),
  ]);
  mocks.listTeams.mockResolvedValue([
    {
      id: "t1",
      name: "登录项目组",
      memberIds: ["a"],
      isSystem: false,
      createdAt: "",
      updatedAt: "",
    },
  ]);
  mocks.setArchived.mockResolvedValue(undefined);
});

describe("ConversationsPanel", () => {
  it("shows team badge, unread count and opens the setup dialog", async () => {
    const user = userEvent.setup();
    renderPanel();

    expect(await screen.findByText("登录流程设计")).toBeInTheDocument();
    expect(screen.getByText("3")).toBeInTheDocument();
    expect(screen.getAllByText(/登录项目组/).length).toBeGreaterThan(0);

    await user.click(screen.getByRole("button", { name: "新建会话" }));
    expect(useUiStore.getState().setupDialog).toBe("conversation");

    await user.click(screen.getByRole("button", { name: "管理团队" }));
    expect(useUiStore.getState().setupDialog).toBe("teams");
  });

  it("archives a conversation", async () => {
    const user = userEvent.setup();
    renderPanel();

    await screen.findByText("登录流程设计");
    await user.click(screen.getByRole("button", { name: "归档会话" }));

    expect(mocks.setArchived).toHaveBeenCalledWith("c1", true);
  });
});
