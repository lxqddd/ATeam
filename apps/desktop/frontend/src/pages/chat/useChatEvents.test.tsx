import { act, renderHook, waitFor } from "@testing-library/react";
import { useState } from "react";
import { beforeEach, describe, expect, it, vi } from "vitest";
import type { Message } from "../../../bindings/github.com/lxqddd/ATeam/internal/chat/models";
import type { MessagePart } from "../../lib/events";
import { translate } from "../../lib/i18n";
import type { Member, PendingConfirmation } from "./types";
import { useChatEvents } from "./useChatEvents";

const mocks = vi.hoisted(() => {
  type Handler = (payload: never) => void;
  return {
    handlers: {} as Partial<Record<string, Handler>>,
    unsubs: [] as Array<() => void>,
    markRead: vi.fn(() => Promise.resolve()),
    refreshSidebar: vi.fn(),
  };
});

vi.mock("../../lib/events", () => {
  const record = (key: string) => (callback: (payload: never) => void) => {
    mocks.handlers[key] = callback;
    const unsub = vi.fn();
    mocks.unsubs.push(unsub);
    return unsub;
  };
  return {
    onMessageCreated: record("created"),
    onMessageDelta: record("delta"),
    onMessageUpdated: record("updated"),
    onMessageDeleted: record("deleted"),
    onMessagePart: record("part"),
    onUsage: record("usage"),
    onAgentStatus: record("status"),
    onRouting: record("routing"),
    onToolConfirmation: record("confirmation"),
    onConversationError: record("error"),
  };
});

vi.mock(
  "../../../bindings/github.com/lxqddd/ATeam/internal/api/conversationservice",
  () => ({ MarkConversationRead: mocks.markRead }),
);

function emit(event: string, payload?: unknown) {
  const handler = mocks.handlers[event] as
    | ((payload?: unknown) => void)
    | undefined;
  if (!handler) throw new Error(`no handler for ${event}`);
  act(() => handler(payload));
}

const members = new Map<string, Member>([
  ["a1", { id: "a1", name: "Alice", role: "architect", avatarPath: "" }],
]);

function useHarness(conversationID = "conv-1") {
  const [messages, setMessages] = useState<Message[]>([]);
  const [streamingIDs, setStreamingIDs] = useState<Set<string>>(new Set());
  const [liveThinking, setLiveThinking] = useState<Record<string, string>>({});
  const [liveParts, setLiveParts] = useState<Record<string, MessagePart[]>>({});
  const [runEnds, setRunEnds] = useState<Record<string, number>>({});
  const [usageRefresh, setUsageRefresh] = useState(0);
  const [agentStatuses, setAgentStatuses] = useState<Record<string, string>>(
    {},
  );
  const [routingIDs, setRoutingIDs] = useState<Set<string>>(new Set());
  const [pendingConfirmations, setPendingConfirmations] = useState<
    PendingConfirmation[]
  >([]);
  const [error, setError] = useState("");

  useChatEvents({
    conversationID,
    memberByID: members,
    canMarkRead: true,
    refreshSidebar: mocks.refreshSidebar,
    setMessages,
    setStreamingIDs,
    setLiveThinking,
    setLiveParts,
    setRunEnds,
    setUsageRefresh,
    setAgentStatuses,
    setRoutingIDs,
    setPendingConfirmations,
    setError,
  });

  return {
    messages,
    streamingIDs,
    liveThinking,
    liveParts,
    runEnds,
    usageRefresh,
    agentStatuses,
    routingIDs,
    pendingConfirmations,
    error,
  };
}

function create(
  id: string,
  role: "user" | "agent",
  status: string,
  conversationId = "conv-1",
) {
  emit("created", {
    id,
    conversationId,
    role,
    agentId: role === "agent" ? "a1" : undefined,
    content: "",
    status,
  });
}

beforeEach(() => {
  mocks.handlers = {};
  mocks.unsubs = [];
  mocks.markRead.mockClear();
  mocks.refreshSidebar.mockClear();
});

describe("useChatEvents", () => {
  it("adds created messages and tracks streaming agent replies", async () => {
    const { result } = renderHook(() => useHarness());
    create("m1", "agent", "streaming");

    expect(result.current.messages).toHaveLength(1);
    expect(result.current.streamingIDs.has("m1")).toBe(true);
    await waitFor(() =>
      expect(mocks.markRead).toHaveBeenCalledWith("conv-1", 0),
    );
    await waitFor(() => expect(mocks.refreshSidebar).toHaveBeenCalled());
  });

  it("ignores messages from other conversations", () => {
    const { result } = renderHook(() => useHarness());
    create("m2", "agent", "streaming", "conv-2");
    expect(result.current.messages).toHaveLength(0);
    expect(result.current.streamingIDs.size).toBe(0);
  });

  it("appends text deltas and accumulates thinking separately", () => {
    const { result } = renderHook(() => useHarness());
    create("m1", "user", "done");

    emit("delta", { messageId: "m1", kind: "text", delta: "he" });
    emit("delta", { messageId: "m1", kind: "text", delta: "llo" });
    expect(result.current.messages[0].content).toBe("hello");

    emit("delta", { messageId: "m1", kind: "thinking", delta: "hm" });
    emit("delta", { messageId: "m1", kind: "thinking", delta: "m" });
    expect(result.current.liveThinking.m1).toBe("hmm");
  });

  it("clears streaming state and stamps the run end on completion", async () => {
    const { result } = renderHook(() => useHarness());
    create("m1", "agent", "streaming");
    emit("delta", { messageId: "m1", kind: "thinking", delta: "hmm" });

    emit("updated", {
      id: "m1",
      conversationId: "conv-1",
      role: "agent",
      agentId: "a1",
      content: "done",
      status: "done",
    });

    expect(result.current.messages[0].content).toBe("done");
    expect(result.current.streamingIDs.has("m1")).toBe(false);
    expect(result.current.runEnds.m1).toBeTypeOf("number");
    expect(result.current.liveThinking.m1).toBeUndefined();
    // Creation and completion coalesce into a single read report.
    await waitFor(() => expect(mocks.markRead).toHaveBeenCalledTimes(1));
  });

  it("coalesces read reports across a multi-agent burst", async () => {
    renderHook(() => useHarness());
    create("m1", "agent", "streaming");
    create("m2", "agent", "streaming");
    emit("updated", {
      id: "m1",
      conversationId: "conv-1",
      role: "agent",
      agentId: "a1",
      content: "one",
      status: "done",
    });
    emit("updated", {
      id: "m2",
      conversationId: "conv-1",
      role: "agent",
      agentId: "a1",
      content: "two",
      status: "done",
    });

    await waitFor(() => expect(mocks.markRead).toHaveBeenCalledTimes(1));
    await waitFor(() => expect(mocks.refreshSidebar).toHaveBeenCalledTimes(1));
  });

  it("flushes a pending read report on unmount", async () => {
    const { unmount } = renderHook(() => useHarness());
    create("m1", "agent", "streaming");

    unmount();

    expect(mocks.markRead).toHaveBeenCalledTimes(1);
    await waitFor(() => expect(mocks.refreshSidebar).toHaveBeenCalledTimes(1));
  });

  it("drops the previous run's state when a reply restarts", () => {
    const { result } = renderHook(() => useHarness());
    create("m1", "agent", "streaming");
    emit("part", {
      messageId: "m1",
      part: { type: "toolCall", id: "c1", name: "read" },
    });
    emit("delta", { messageId: "m1", kind: "thinking", delta: "hmm" });
    emit("updated", {
      id: "m1",
      conversationId: "conv-1",
      role: "agent",
      agentId: "a1",
      content: "",
      status: "done",
    });
    expect(result.current.runEnds.m1).toBeTypeOf("number");

    emit("updated", {
      id: "m1",
      conversationId: "conv-1",
      role: "agent",
      agentId: "a1",
      content: "",
      status: "streaming",
    });

    expect(result.current.liveParts.m1).toBeUndefined();
    expect(result.current.runEnds.m1).toBeUndefined();
    expect(result.current.liveThinking.m1).toBeUndefined();
    expect(result.current.streamingIDs.has("m1")).toBe(true);
  });

  it("removes deleted messages and their live state", () => {
    const { result } = renderHook(() => useHarness());
    create("m1", "agent", "streaming");
    emit("part", {
      messageId: "m1",
      part: { type: "toolCall", id: "c1", name: "read" },
    });
    emit("delta", { messageId: "m1", kind: "thinking", delta: "hm" });

    emit("deleted", "m1");

    expect(result.current.messages).toHaveLength(0);
    expect(result.current.streamingIDs.has("m1")).toBe(false);
    expect(result.current.liveParts.m1).toBeUndefined();
    expect(result.current.liveThinking.m1).toBeUndefined();
    expect(result.current.runEnds.m1).toBeUndefined();
  });

  it("pairs tool results with calls and stamps start and end times", () => {
    const { result } = renderHook(() => useHarness());
    create("m1", "agent", "streaming");

    emit("part", {
      messageId: "m1",
      part: { type: "toolCall", id: "c1", name: "read" },
    });
    emit("part", {
      messageId: "m1",
      part: { type: "toolResult", id: "c1", content: "ok" },
    });

    const parts = result.current.liveParts.m1;
    expect(parts).toHaveLength(2);
    expect(parts[0].type).toBe("toolCall");
    expect(parts[0].startedAt).toBeTypeOf("number");
    expect(parts[0].endedAt).toBeTypeOf("number");
    expect(parts[1].type).toBe("toolResult");
    expect(parts[1].endedAt).toBeTypeOf("number");
  });

  it("bumps usage only for the active conversation", () => {
    const { result } = renderHook(() => useHarness());
    emit("usage", { conversationId: "conv-1", agentId: "a1" });
    emit("usage", { conversationId: "conv-2", agentId: "a1" });
    expect(result.current.usageRefresh).toBe(1);
  });

  it("tracks agent statuses for this conversation", () => {
    const { result } = renderHook(() => useHarness());
    emit("status", { conversationId: "conv-1", agentId: "a1", status: "thinking" });
    emit("status", { conversationId: "conv-2", agentId: "a1", status: "idle" });
    emit("status", { agentId: "a1", status: "tool" });
    expect(result.current.agentStatuses.a1).toBe("tool");
  });

  it("tracks routing and applies the final route to the message", () => {
    const { result } = renderHook(() => useHarness());
    create("u1", "user", "done");

    emit("routing", {
      conversationId: "conv-1",
      userMessageId: "u1",
      status: "started",
    });
    expect(result.current.routingIDs.has("u1")).toBe(true);

    emit("routing", {
      conversationId: "conv-1",
      userMessageId: "u1",
      status: "done",
      action: "delegate",
      targets: ["a1"],
      reason: "user_specified",
      fallback: false,
      rerouted: true,
    });
    expect(result.current.routingIDs.has("u1")).toBe(false);
    expect(result.current.messages[0].route?.action).toBe("delegate");
    expect(result.current.messages[0].route?.targets).toEqual(["a1"]);
    expect(result.current.messages[0].route?.rerouted).toBe(true);
  });

  it("deduplicates tool confirmations and resolves the agent name", () => {
    const { result } = renderHook(() => useHarness());
    const event = {
      conversationId: "conv-1",
      agentId: "a1",
      messageId: "m1",
    };
    emit("confirmation", event);
    emit("confirmation", event);
    emit("confirmation", {
      conversationId: "conv-2",
      agentId: "a1",
      messageId: "m2",
    });

    expect(result.current.pendingConfirmations).toHaveLength(1);
    expect(result.current.pendingConfirmations[0]).toMatchObject({
      agentId: "a1",
      messageId: "m1",
      agentName: "Alice",
    });

    emit("confirmation", {
      conversationId: "conv-1",
      agentId: "",
      messageId: "m3",
    });
    expect(result.current.pendingConfirmations[1].agentName).toBe(
      translate("zh-CN", "chat.route.lead"),
    );
  });

  it("sets and scopes conversation errors", () => {
    const { result } = renderHook(() => useHarness());
    emit("error", { conversationId: "conv-2", message: "other" });
    expect(result.current.error).toBe("");
    emit("error", { conversationId: "conv-1", message: "boom" });
    expect(result.current.error).toBe("boom");
    emit("error", { message: "global" });
    expect(result.current.error).toBe("global");
  });

  it("unsubscribes every listener on unmount", () => {
    const { unmount } = renderHook(() => useHarness());
    expect(mocks.unsubs).toHaveLength(10);
    unmount();
    for (const unsub of mocks.unsubs) {
      expect(unsub).toHaveBeenCalled();
    }
  });
});
