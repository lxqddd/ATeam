import { act, render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { MemoryRouter, Route, Routes } from "react-router-dom";
import { beforeEach, describe, expect, it, vi } from "vitest";
import type { ComponentType } from "react";

const mocks = vi.hoisted(() => ({
  defaultConversationID: vi.fn(),
  getMessages: vi.fn(),
  sendMessage: vi.fn(),
  stopMessage: vi.fn(),
  retryMessage: vi.fn(),
  resendMessage: vi.fn(),
  rerouteMessage: vi.fn(),
  deleteMessage: vi.fn(),
  confirmTools: vi.fn(),
  getConversation: vi.fn(),
  markConversationRead: vi.fn(),
  getTeam: vi.fn(),
  listAgents: vi.fn(),
}));

vi.mock("../../../bindings/github.com/lxqddd/ATeam/internal/chat/chatservice", () => ({
  DefaultConversationID: mocks.defaultConversationID,
  GetMessages: mocks.getMessages,
  SendMessage: mocks.sendMessage,
  StopMessage: mocks.stopMessage,
  RetryMessage: mocks.retryMessage,
  ResendMessage: mocks.resendMessage,
  RerouteMessage: mocks.rerouteMessage,
  DeleteMessage: mocks.deleteMessage,
  ConfirmTools: mocks.confirmTools,
}));

vi.mock("../../../bindings/github.com/lxqddd/ATeam/internal/api/conversationservice", () => ({
  GetConversation: mocks.getConversation,
  MarkConversationRead: mocks.markConversationRead,
  ListConversations: vi.fn().mockResolvedValue([]),
}));

vi.mock("../../../bindings/github.com/lxqddd/ATeam/internal/api/teamservice", () => ({
  GetTeam: mocks.getTeam,
  ListTeams: vi.fn().mockResolvedValue([]),
}));

vi.mock("../../../bindings/github.com/lxqddd/ATeam/internal/api/agentservice", () => ({
  ListAgents: mocks.listAgents,
}));

const eventCallbacks = vi.hoisted(() => ({
  created: null as ((message: Record<string, unknown>) => void) | null,
  routing: null as ((event: Record<string, unknown>) => void) | null,
  confirmation: null as ((event: Record<string, unknown>) => void) | null,
  agentStatus: null as ((event: Record<string, unknown>) => void) | null,
}));

vi.mock("../../lib/events", () => ({
  onMessageCreated: (cb: (message: Record<string, unknown>) => void) => {
    eventCallbacks.created = cb;
    return () => {};
  },
  onMessageDelta: () => () => {},
  onMessageUpdated: () => () => {},
  onMessageDeleted: () => () => {},
  onMessagePart: () => () => {},
  onUsage: () => () => {},
  onRouting: (cb: (event: Record<string, unknown>) => void) => {
    eventCallbacks.routing = cb;
    return () => {};
  },
  onToolConfirmation: (cb: (event: Record<string, unknown>) => void) => {
    eventCallbacks.confirmation = cb;
    return () => {};
  },
  onConversationError: () => () => {},
  onAgentStatus: (cb: (event: Record<string, unknown>) => void) => {
    eventCallbacks.agentStatus = cb;
    return () => {};
  },
}));

import { ChatPage } from "./ChatPage";
import { useSettingsStore } from "../../stores/settings";
import { useUiStore } from "../../stores/ui";
import {
  getSessionTranscriptView,
  resetTranscriptViewsForTest,
  setGlobalTranscriptView,
} from "../../lib/transcriptView";

const conversation = {
  id: "c1",
  teamId: "t1",
  title: "设计讨论",
  workspacePath: "",
  archived: false,
  lastReadSeq: 0,
  unread: 0,
  createdAt: "2026-11-28T00:00:00Z",
  updatedAt: "2026-11-28T00:00:00Z",
};

const alice = {
  id: "a",
  name: "Alice",
  avatarPath: "",
  role: "架构师",
  description: "",
  systemPrompt: "",
  modelId: "model-1",
  thinkingLevel: "off",
  toolsLevel: "none",
  enabled: true,
  isSystem: false,
  createdAt: "",
  updatedAt: "",
};

const bob = {
  ...alice,
  id: "b",
  name: "Bob",
  role: "前端",
  enabled: false,
};

function setLeadModel(modelID = "model-1") {
  useSettingsStore.setState({
    loaded: true,
    settings: {
      theme: "light",
      locale: "zh-CN",
      backgroundPath: "",
      backgroundDim: 0.35,
      backgroundBlur: 8,
      leadModelId: modelID,
      dataDir: "/tmp/ateam",
      version: "0.1.0",
    },
  });
}

function renderPage(conversationID = "c1") {
  const Page = ChatPage as ComponentType;
  return render(
    <MemoryRouter initialEntries={[`/chat/${conversationID}`]}>
      <Routes>
        <Route path="/chat/:conversationId" element={<Page />} />
      </Routes>
    </MemoryRouter>,
  );
}

function longConversation(count: number) {
  return Array.from({ length: count }, (_, i) => ({
    id: `u${i + 1}`,
    conversationId: "c1",
    role: "user" as const,
    content: `消息 ${i + 1}`,
    status: "done",
    seq: i + 1,
    createdAt: "",
  }));
}

// jsdom has no layout and no Element.prototype.scrollTo, so the virtualizer's
// scroll commands are invisible unless the geometry and the method are stubbed.
// The end offset mirrors a real browser: scrollHeight minus the viewport.
function mockScrollGeometry(scrollHeight: number) {
  const clientHeight = vi
    .spyOn(Element.prototype, "clientHeight", "get")
    .mockReturnValue(600);
  const clientWidth = vi
    .spyOn(Element.prototype, "clientWidth", "get")
    .mockReturnValue(800);
  const scrollHeightSpy = vi
    .spyOn(Element.prototype, "scrollHeight", "get")
    .mockReturnValue(scrollHeight);
  const scrollTo = vi.fn();
  const prototype = Element.prototype as unknown as Record<string, unknown>;
  const hadScrollTo = "scrollTo" in prototype;
  const originalScrollTo = prototype.scrollTo;
  Object.defineProperty(prototype, "scrollTo", {
    configurable: true,
    writable: true,
    value: scrollTo,
  });
  return {
    scrollTo,
    endOffset: scrollHeight - 600,
    restore() {
      clientHeight.mockRestore();
      clientWidth.mockRestore();
      scrollHeightSpy.mockRestore();
      if (hadScrollTo) {
        Object.defineProperty(prototype, "scrollTo", {
          configurable: true,
          writable: true,
          value: originalScrollTo,
        });
      } else {
        delete prototype.scrollTo;
      }
    },
  };
}

function maxScrollTop(scrollTo: ReturnType<typeof vi.fn>): number {
  let max = 0;
  for (const [options] of scrollTo.mock.calls) {
    const top = Number((options as ScrollToOptions | undefined)?.top ?? 0);
    if (top > max) max = top;
  }
  return max;
}

beforeEach(() => {
  vi.clearAllMocks();
  resetTranscriptViewsForTest();
  eventCallbacks.created = null;
  eventCallbacks.routing = null;
  eventCallbacks.confirmation = null;
  eventCallbacks.agentStatus = null;
  localStorage.removeItem("ateam.teamPanel.collapsed");
  useUiStore.setState({ teamPanelCollapsed: false, lastRename: null });
  mocks.defaultConversationID.mockResolvedValue("c1");
  mocks.getMessages.mockResolvedValue([]);
  mocks.getConversation.mockResolvedValue(conversation);
  mocks.getTeam.mockResolvedValue({
    id: "t1",
    name: "Team",
    memberIds: ["a"],
    isSystem: false,
    createdAt: "",
    updatedAt: "",
  });
  mocks.listAgents.mockResolvedValue([alice]);
  mocks.sendMessage.mockResolvedValue("user-id");
  mocks.markConversationRead.mockResolvedValue(undefined);
  setLeadModel();
});

describe("ChatPage", () => {
  it("loads history, members and the routing explanation", async () => {
    mocks.getMessages.mockResolvedValue([
      {
        id: "u1",
        conversationId: "c1",
        role: "user",
        content: "设计一下",
        status: "done",
        seq: 1,
        createdAt: "",
        route: {
          action: "delegate",
          targets: ["a"],
          reason: "架构问题",
          fallback: false,
        },
      },
      {
        id: "m1",
        conversationId: "c1",
        role: "agent",
        agentId: "a",
        content: "好的，我来设计",
        status: "done",
        seq: 2,
        createdAt: "",
      },
    ]);

    renderPage();

    expect(await screen.findByText("设计一下")).toBeInTheDocument();
    expect(screen.getByText(/主 Agent → Alice/)).toBeInTheDocument();
    expect(screen.getByText(/架构问题/)).toBeInTheDocument();
    expect(screen.getByText("好的，我来设计")).toBeInTheDocument();
    expect(screen.getByText(/1 位成员/)).toBeInTheDocument();
  });

  it("shows the selected workspace in the header", async () => {
    mocks.getConversation.mockResolvedValue({
      ...conversation,
      workspacePath: "/Users/dev/ateam-demo",
    });

    renderPage();

    const header = await screen.findByRole("banner");
    expect(
      await within(header).findByText("/Users/dev/ateam-demo"),
    ).toBeInTheDocument();
  });

  it("shows the app data directory fallback without a workspace", async () => {
    renderPage();

    const header = await screen.findByRole("banner");
    expect(
      await within(header).findByText("使用应用数据目录"),
    ).toBeInTheDocument();
  });

  it("sends the draft with a selected mention", async () => {
    const user = userEvent.setup();
    renderPage();

    const input = await screen.findByPlaceholderText(/发消息/);
    await user.type(input, "hello @Ali");
    const option = await screen.findByRole("option", { name: /Alice/ });
    await user.click(option);

    const listbox = screen.queryByRole("listbox");
    expect(listbox).not.toBeInTheDocument();
    expect(screen.getByText("@Alice")).toBeInTheDocument();

    await user.click(screen.getByRole("button", { name: "发送" }));

    expect(mocks.sendMessage).toHaveBeenCalledWith("c1", "hello", ["a"]);
    expect(input).toHaveValue("");
  });

  it("allows queueing a message while the current round streams", async () => {
    mocks.getMessages.mockResolvedValue([
      {
        id: "m1",
        conversationId: "c1",
        role: "agent",
        agentId: "a",
        content: "working",
        status: "streaming",
        seq: 1,
        createdAt: "",
      },
    ]);
    const user = userEvent.setup();
    renderPage();

    expect(
      await screen.findByText("当前轮进行中，新消息会排队。"),
    ).toBeInTheDocument();
    const input = screen.getByPlaceholderText(/发消息/);
    await user.type(input, "second");
    await user.click(screen.getByRole("button", { name: "发送" }));

    expect(mocks.sendMessage).toHaveBeenCalledWith("c1", "second", []);
  });

  it("stops, retries and deletes messages", async () => {
    mocks.getMessages.mockResolvedValue([
      {
        id: "u1",
        conversationId: "c1",
        role: "user",
        content: "question",
        status: "done",
        seq: 1,
        createdAt: "",
      },
      {
        id: "m1",
        conversationId: "c1",
        role: "agent",
        agentId: "a",
        content: "failed",
        status: "error",
        error: "boom",
        seq: 2,
        createdAt: "",
      },
      {
        id: "m2",
        conversationId: "c1",
        role: "agent",
        agentId: "a",
        content: "working",
        status: "streaming",
        seq: 3,
        createdAt: "",
      },
    ]);
    const user = userEvent.setup();
    renderPage();

    await user.click(await screen.findByRole("button", { name: "重试" }));
    expect(mocks.retryMessage).toHaveBeenCalledWith("m1");

    await user.click(screen.getByRole("button", { name: "停止" }));
    expect(mocks.stopMessage).toHaveBeenCalledWith("m2");

    const deleteButtons = screen.getAllByRole("button", { name: "删除消息" });
    await user.click(deleteButtons[0]);
    expect(mocks.deleteMessage).toHaveBeenCalledWith("u1");
  });

  it("shows a resend action for interrupted queued messages", async () => {
    mocks.getMessages.mockResolvedValue([
      {
        id: "u1",
        conversationId: "c1",
        role: "user",
        content: "queued question",
        status: "error",
        error: "应用退出时该消息仍在排队，未被执行，请重新发送",
        seq: 1,
        createdAt: "",
      },
    ]);
    const user = userEvent.setup();
    renderPage();

    expect(
      await screen.findByText("应用退出时该消息仍在排队，未被执行，请重新发送"),
    ).toBeInTheDocument();
    await user.click(screen.getByRole("button", { name: "重新发送" }));
    expect(mocks.resendMessage).toHaveBeenCalledWith("u1");
  });

  it("updates the route bar from live routing events", async () => {
    mocks.getMessages.mockResolvedValue([
      {
        id: "u1",
        conversationId: "c1",
        role: "user",
        content: "前端怎么拆",
        status: "done",
        seq: 1,
        createdAt: "",
      },
    ]);
    renderPage();

    await screen.findByText("前端怎么拆");
    await screen.findByText(/1 位成员/);

    act(() => {
      eventCallbacks.routing?.({
        conversationId: "c1",
        userMessageId: "u1",
        status: "done",
        action: "delegate",
        targets: ["a"],
        reason: "前端问题",
      });
    });

    expect(
      await screen.findByText(/主 Agent → Alice · 前端问题/),
    ).toBeInTheDocument();
  });

  it("reroutes a running answer to another member", async () => {
    mocks.listAgents.mockResolvedValue([
      alice,
      { ...alice, id: "b", name: "Bob", role: "前端" },
    ]);
    mocks.getTeam.mockResolvedValue({
      id: "t1",
      name: "Team",
      memberIds: ["a", "b"],
      isSystem: false,
      createdAt: "",
      updatedAt: "",
    });
    mocks.getMessages.mockResolvedValue([
      {
        id: "u1",
        conversationId: "c1",
        role: "user",
        content: "怎么拆",
        status: "done",
        seq: 1,
        createdAt: "",
        route: {
          action: "delegate",
          targets: ["a"],
          reason: "架构",
        },
      },
      {
        id: "m1",
        conversationId: "c1",
        role: "agent",
        agentId: "a",
        content: "working",
        status: "streaming",
        seq: 2,
        createdAt: "",
      },
    ]);
    const user = userEvent.setup();
    renderPage();

    await user.click(
      await screen.findByRole("button", { name: "换人回答" }),
    );
    await user.click(screen.getByRole("button", { name: "Bob" }));

    expect(mocks.rerouteMessage).toHaveBeenCalledWith("u1", "b");
  });

  it("asks before a full-tool agent runs", async () => {
    renderPage();
    await screen.findByPlaceholderText(/发消息/);

    act(() => {
      eventCallbacks.confirmation?.({
        conversationId: "c1",
        agentId: "a",
        messageId: "m1",
      });
    });

    expect(
      screen.getByRole("dialog", { name: "允许完整工具？" }),
    ).toBeInTheDocument();
    const user = userEvent.setup();
    await user.click(screen.getByRole("button", { name: "允许" }));
    expect(mocks.confirmTools).toHaveBeenCalledWith("c1", "a", true);
  });

  it("collapses tools into the minimal activity row until expanded", async () => {
    mocks.getMessages.mockResolvedValue([
      {
        id: "m1",
        conversationId: "c1",
        role: "agent",
        agentId: "a",
        content: "done",
        contentJson: JSON.stringify([
          { type: "text", text: "done" },
          {
            type: "toolCall",
            id: "c1",
            name: "read",
            arguments: { path: "a.go" },
          },
          {
            type: "toolResult",
            id: "c1",
            name: "read",
            content: "file body",
          },
        ]),
        status: "done",
        seq: 1,
        createdAt: "",
      },
    ]);
    const user = userEvent.setup();
    renderPage();

    const bar = await screen.findByRole("button", { name: "步骤记录" });
    expect(screen.queryByText("read")).not.toBeInTheDocument();
    await user.click(bar);
    expect(await screen.findByText("read")).toBeInTheDocument();
    await user.click(screen.getByText("read"));
    expect(screen.getByText("file body")).toBeInTheDocument();
  });

  it("switches the transcript view for the current conversation", async () => {
    mocks.getMessages.mockResolvedValue([
      {
        id: "m1",
        conversationId: "c1",
        role: "agent",
        agentId: "a",
        content: "done",
        contentJson: JSON.stringify([
          {
            type: "toolCall",
            id: "c1",
            name: "read",
            arguments: { path: "a.go" },
          },
          {
            type: "toolResult",
            id: "c1",
            name: "read",
            content: "file body",
          },
        ]),
        status: "done",
        seq: 1,
        createdAt: "",
      },
    ]);
    const user = userEvent.setup();
    renderPage();

    const select = await screen.findByRole("combobox", {
      name: "显示详细程度",
    });
    await user.selectOptions(select, "verbose");
    expect(await screen.findByText("file body")).toBeInTheDocument();
    expect(getSessionTranscriptView("c1")).toBe("verbose");

    await user.selectOptions(select, "");
    expect(
      await screen.findByRole("button", { name: "步骤记录" }),
    ).toBeInTheDocument();
    expect(getSessionTranscriptView("c1")).toBeNull();
  });

  it("keeps a thinking summary when there are no tool calls in normal view", async () => {
    setGlobalTranscriptView("normal");
    mocks.getMessages.mockResolvedValue([
      {
        id: "m1",
        conversationId: "c1",
        role: "agent",
        agentId: "a",
        content: "answer",
        contentJson: JSON.stringify([
          { type: "thinking", content: "weigh options" },
        ]),
        status: "done",
        seq: 1,
        createdAt: "",
      },
    ]);
    renderPage();

    expect(await screen.findByText("已思考")).toBeInTheDocument();
    expect(screen.getByText("weigh options")).toBeInTheDocument();
  });

  it("renders markdown, code copy and thinking in the verbose view", async () => {
    setGlobalTranscriptView("verbose");
    mocks.getMessages.mockResolvedValue([
      {
        id: "m1",
        conversationId: "c1",
        role: "agent",
        agentId: "a",
        content: "**bold** answer\n\n```js\nconst x = 1;\n```",
        contentJson: JSON.stringify([
          { type: "thinking", content: "plan step" },
          { type: "text", text: "**bold** answer" },
        ]),
        status: "done",
        seq: 1,
        createdAt: "",
      },
    ]);
    renderPage();

    const bold = await screen.findByText("bold");
    expect(bold.tagName).toBe("STRONG");
    expect(screen.getByText("已思考")).toBeInTheDocument();
    expect(screen.getByText("plan step")).toBeInTheDocument();
    expect(
      screen.getByRole("button", { name: "复制代码" }),
    ).toBeInTheDocument();
  });

  it("collapses long messages until expanded", async () => {
    mocks.getMessages.mockResolvedValue([
      {
        id: "m1",
        conversationId: "c1",
        role: "agent",
        agentId: "a",
        content: "长消息".repeat(1200),
        status: "done",
        seq: 1,
        createdAt: "",
      },
    ]);
    const user = userEvent.setup();
    renderPage();

    const toggle = await screen.findByRole("button", { name: "展开全文" });
    await user.click(toggle);
    expect(screen.getByRole("button", { name: "收起" })).toBeInTheDocument();
  });

  it("virtualizes very long conversations", async () => {
    const heightSpy = vi
      .spyOn(Element.prototype, "clientHeight", "get")
      .mockReturnValue(600);
    const widthSpy = vi
      .spyOn(Element.prototype, "clientWidth", "get")
      .mockReturnValue(800);
    const messages = Array.from({ length: 301 }, (_, i) => ({
      id: `u${i + 1}`,
      conversationId: "c1",
      role: "user",
      content: `消息 ${i + 1}`,
      status: "done",
      seq: i + 1,
      createdAt: "",
    }));
    mocks.getMessages.mockResolvedValue(messages);
    renderPage();

    try {
      const list = await screen.findByTestId("message-list");
      expect((await screen.findAllByText(/消息 \d+/)).length).toBeGreaterThan(0);
      expect(list).toHaveAttribute("data-virtualized", "true");
      const rendered = list.querySelectorAll("[data-index]");
      expect(rendered.length).toBeGreaterThan(0);
      expect(rendered.length).toBeLessThan(301);
      expect(await screen.findByText("消息 301")).toBeInTheDocument();
    } finally {
      heightSpy.mockRestore();
      widthSpy.mockRestore();
    }
  });

  it("scrolls a virtualized conversation to the end", async () => {
    const geometry = mockScrollGeometry(301 * 120 + 32);
    mocks.getMessages.mockResolvedValue(longConversation(301));
    renderPage();

    try {
      await screen.findByTestId("message-list");
      await waitFor(() => expect(geometry.scrollTo).toHaveBeenCalled());
      expect(maxScrollTop(geometry.scrollTo)).toBe(geometry.endOffset);
    } finally {
      geometry.restore();
    }
  });

  it("keeps a virtualized conversation pinned to the end when a message arrives", async () => {
    const geometry = mockScrollGeometry(301 * 120 + 32);
    mocks.getMessages.mockResolvedValue(longConversation(301));
    renderPage();

    try {
      const list = await screen.findByTestId("message-list");
      await waitFor(() => expect(geometry.scrollTo).toHaveBeenCalled());

      geometry.scrollTo.mockClear();
      act(() => {
        eventCallbacks.created?.({
          id: "u302",
          conversationId: "c1",
          role: "user",
          content: "消息 302",
          status: "done",
          seq: 302,
          createdAt: "",
        });
      });

      await waitFor(() => expect(geometry.scrollTo).toHaveBeenCalled());
      expect(list).toHaveAttribute("data-virtualized", "true");
      expect(maxScrollTop(geometry.scrollTo)).toBe(geometry.endOffset);
    } finally {
      geometry.restore();
    }
  });

  it("renders every message up to the virtualization threshold", async () => {
    const messages = Array.from({ length: 300 }, (_, i) => ({
      id: `u${i + 1}`,
      conversationId: "c1",
      role: "user",
      content: `消息 ${i + 1}`,
      status: "done",
      seq: i + 1,
      createdAt: "",
    }));
    mocks.getMessages.mockResolvedValue(messages);
    renderPage();

    const list = await screen.findByTestId("message-list");
    expect(await screen.findByText("消息 300")).toBeInTheDocument();
    expect(list).not.toHaveAttribute("data-virtualized");
  });

  it("keeps the composer disabled until a lead model is configured", () => {
    setLeadModel("");

    renderPage();

    const dialog = screen.getByText(/先配置主 Agent 模型/);
    expect(dialog).toBeInTheDocument();
    expect(screen.queryByPlaceholderText(/发消息/)).not.toBeInTheDocument();
  });

  it("shows team members with live status from agent-status events", async () => {
    mocks.getTeam.mockResolvedValue({
      id: "t1",
      name: "Team",
      memberIds: ["a", "b"],
      isSystem: false,
      createdAt: "",
      updatedAt: "",
    });
    mocks.listAgents.mockResolvedValue([alice, bob]);

    renderPage();

    const panel = await screen.findByTestId("team-panel");
    expect(within(panel).getByText("Alice")).toBeInTheDocument();
    expect(within(panel).getByText("在线")).toBeInTheDocument();
    expect(within(panel).getByText("已停用")).toBeInTheDocument();

    act(() => {
      eventCallbacks.agentStatus?.({
        conversationId: "c1",
        agentId: "a",
        status: "thinking",
      });
    });
    expect(within(panel).getByText("思考中")).toBeInTheDocument();

    act(() => {
      eventCallbacks.agentStatus?.({
        conversationId: "c1",
        agentId: "a",
        status: "tool",
      });
    });
    expect(within(panel).getByText("调用工具")).toBeInTheDocument();

    act(() => {
      eventCallbacks.agentStatus?.({
        conversationId: "c1",
        agentId: "a",
        status: "error",
      });
    });
    expect(within(panel).getByText("异常")).toBeInTheDocument();

    act(() => {
      eventCallbacks.agentStatus?.({
        conversationId: "c1",
        agentId: "a",
        status: "idle",
      });
    });
    expect(within(panel).getByText("在线")).toBeInTheDocument();
  });

  it("collapses the team panel and persists the choice", async () => {
    renderPage();

    const panel = await screen.findByTestId("team-panel");
    expect(within(panel).getByTestId("team-panel-members")).toBeInTheDocument();

    await userEvent.click(
      within(panel).getByRole("button", { name: "收起团队面板" }),
    );

    expect(screen.queryByTestId("team-panel-members")).not.toBeInTheDocument();
    expect(localStorage.getItem("ateam.teamPanel.collapsed")).toBe("1");

    await userEvent.click(
      screen.getByRole("button", { name: "展开团队面板" }),
    );

    expect(await screen.findByTestId("team-panel-members")).toBeInTheDocument();
    expect(localStorage.getItem("ateam.teamPanel.collapsed")).toBe("0");
  });

  it("updates the header title when the sidebar renames the conversation", async () => {
    renderPage();

    const header = await screen.findByRole("banner");
    expect(await within(header).findByText("设计讨论")).toBeInTheDocument();

    act(() => {
      useUiStore.getState().recordConversationRename("c1", "改名后的会话");
    });

    expect(await within(header).findByText("改名后的会话")).toBeInTheDocument();
  });
});
