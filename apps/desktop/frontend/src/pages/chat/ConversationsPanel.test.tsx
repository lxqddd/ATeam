import { act, render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { MemoryRouter, Route, Routes } from "react-router-dom";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { ConversationsPanel } from "./ConversationsPanel";
import { useUiStore } from "../../stores/ui";

type UnreadPayload = { conversationId: string; count: number };
type UnreadHandler = (payload: UnreadPayload) => void;

const mocks = vi.hoisted(() => {
  const unreadHandlers: UnreadHandler[] = [];
  return {
    listConversations: vi.fn(),
    setArchived: vi.fn(),
    deleteConversation: vi.fn(),
    renameConversation: vi.fn(),
    listTeams: vi.fn(),
    unreadHandlers,
    emitUnread: (payload: UnreadPayload) => {
      for (const handler of unreadHandlers) handler(payload);
    },
  };
});

vi.mock("../../../bindings/github.com/lxqddd/ATeam/internal/api/conversationservice", () => ({
  ListConversations: mocks.listConversations,
  SetConversationArchived: mocks.setArchived,
  DeleteConversation: mocks.deleteConversation,
  RenameConversation: mocks.renameConversation,
}));

vi.mock("../../../bindings/github.com/lxqddd/ATeam/internal/api/teamservice", () => ({
  ListTeams: mocks.listTeams,
}));

vi.mock("../../lib/events", () => ({
  onMessageCreated: () => () => {},
  onUnread: (callback: UnreadHandler) => {
    mocks.unreadHandlers.push(callback);
    return () => {};
  },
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
  mocks.unreadHandlers.length = 0;
  useUiStore.setState({ setupDialog: null, sidebarVersion: 0, lastRename: null });
  mocks.renameConversation.mockResolvedValue(undefined);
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

  it("applies conversation:unread events to the sidebar badges", async () => {
    renderPanel();
    await screen.findByText("登录流程设计");

    act(() => mocks.emitUnread({ conversationId: "c2", count: 5 }));
    expect(screen.getByText("5")).toBeInTheDocument();

    // Events for the conversation currently open stay hidden; opening it has
    // already marked it read.
    act(() => mocks.emitUnread({ conversationId: "c1", count: 9 }));
    expect(screen.queryByText("9")).toBeNull();
  });

  it("archives a conversation", async () => {
    const user = userEvent.setup();
    renderPanel();

    await screen.findByText("登录流程设计");
    await user.click(screen.getByRole("button", { name: "归档会话" }));

    expect(mocks.setArchived).toHaveBeenCalledWith("c1", true);
  });

  it("renames a conversation and updates the list instantly", async () => {
    const user = userEvent.setup();
    renderPanel();

    const rowButton = await screen.findByRole("button", {
      name: /登录流程设计/,
    });
    const row = rowButton.parentElement as HTMLElement;
    await user.click(within(row).getByRole("button", { name: "重命名会话" }));

    const dialog = screen.getByRole("dialog", { name: "重命名会话" });
    const input = screen.getByLabelText("会话标题");
    expect(input).toHaveValue("登录流程设计");

    await user.clear(input);
    await user.type(input, "新的标题");
    await user.click(within(dialog).getByRole("button", { name: "保存" }));

    expect(mocks.renameConversation).toHaveBeenCalledWith("c1", "新的标题");
    expect(await screen.findByText("新的标题")).toBeInTheDocument();
    expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
    expect(useUiStore.getState().lastRename).toEqual({
      id: "c1",
      title: "新的标题",
      version: 1,
    });
  });

  it("rejects an empty title without calling the backend", async () => {
    const user = userEvent.setup();
    renderPanel();

    const rowButton = await screen.findByRole("button", {
      name: /登录流程设计/,
    });
    const row = rowButton.parentElement as HTMLElement;
    await user.click(within(row).getByRole("button", { name: "重命名会话" }));

    const dialog = screen.getByRole("dialog", { name: "重命名会话" });
    await user.clear(screen.getByLabelText("会话标题"));
    await user.click(within(dialog).getByRole("button", { name: "保存" }));

    expect(mocks.renameConversation).not.toHaveBeenCalled();
    expect(await screen.findByText("标题不能为空")).toBeInTheDocument();
    expect(screen.getByRole("dialog", { name: "重命名会话" })).toBeInTheDocument();
  });
});
