import { useEffect, useMemo, useState } from "react";
import * as AgentService from "../../../bindings/github.com/lxqddd/ATeam/internal/api/agentservice";
import * as ConversationService from "../../../bindings/github.com/lxqddd/ATeam/internal/api/conversationservice";
import * as TeamService from "../../../bindings/github.com/lxqddd/ATeam/internal/api/teamservice";
import * as ChatService from "../../../bindings/github.com/lxqddd/ATeam/internal/chat/chatservice";
import type {
  Message,
  MessageRoute,
} from "../../../bindings/github.com/lxqddd/ATeam/internal/chat/models";
import type { Agent } from "../../../bindings/github.com/lxqddd/ATeam/internal/store/models";
import {
  onAgentStatus,
  onConversationError,
  onMessageCreated,
  onMessageDelta,
  onMessageDeleted,
  onMessagePart,
  onMessageUpdated,
  onRouting,
  onToolConfirmation,
  onUsage,
  type MessagePart,
  type MessagePayload,
} from "../../lib/events";
import { useI18n } from "../../lib/useI18n";
import { useUiStore } from "../../stores/ui";
import {
  errorText,
  LEAD_AGENT_ID,
  toMessage,
  upsert,
} from "./messageUtils";
import type { Member, PendingConfirmation, TeamMember } from "./types";

export function useChatSession(conversationID: string) {
  const { t } = useI18n();
  const refreshSidebar = useUiStore((s) => s.refreshSidebar);
  const lastRename = useUiStore((s) => s.lastRename);

  const [loadedTitle, setLoadedTitle] = useState("");
  const [workspacePath, setWorkspacePath] = useState<string | null>(null);
  const [messages, setMessages] = useState<Message[]>([]);
  const [members, setMembers] = useState<Member[]>([]);
  const [teamMembers, setTeamMembers] = useState<TeamMember[]>([]);
  const [agentStatuses, setAgentStatuses] = useState<Record<string, string>>(
    {},
  );
  const [membersVersion, setMembersVersion] = useState(0);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [canMarkRead, setCanMarkRead] = useState(false);
  const [streamingIDs, setStreamingIDs] = useState<Set<string>>(new Set());
  const [routingIDs, setRoutingIDs] = useState<Set<string>>(new Set());
  const [liveParts, setLiveParts] = useState<Record<string, MessagePart[]>>({});
  const [liveThinking, setLiveThinking] = useState<Record<string, string>>({});
  const [runEnds, setRunEnds] = useState<Record<string, number>>({});
  const [usageRefresh, setUsageRefresh] = useState(0);
  const [pendingConfirmations, setPendingConfirmations] = useState<
    PendingConfirmation[]
  >([]);

  const memberByID = useMemo(
    () => new Map(members.map((member) => [member.id, member])),
    [members],
  );

  function agentName(agentID?: string): string {
    if (!agentID || agentID === LEAD_AGENT_ID) return t("chat.route.lead");
    return memberByID.get(agentID)?.name ?? t("chat.unknownMember");
  }

  function agentAvatar(agentID?: string): string | undefined {
    if (!agentID) return undefined;
    return memberByID.get(agentID)?.avatarPath;
  }

  // A sidebar rename lands in the ui store before the conversation reloads;
  // prefer it so the header updates immediately.
  const title =
    lastRename && lastRename.id === conversationID
      ? lastRename.title
      : loadedTitle;

  useEffect(() => {
    if (!conversationID) return;
    let cancelled = false;

    async function load() {
      const [rows, conversation] = await Promise.all([
        ChatService.GetMessages(conversationID),
        ConversationService.GetConversation(conversationID).catch(() => null),
      ]);
      if (cancelled) return;
      const loaded = rows ?? [];
      setMessages(loaded);
      setStreamingIDs(
        new Set(
          loaded
            .filter(
              (message) =>
                message.role === "agent" && message.status === "streaming",
            )
            .map((message) => message.id),
        ),
      );
      if (conversation) {
        setLoadedTitle(conversation.title ?? "");
        setWorkspacePath(conversation.workspacePath ?? "");
        setCanMarkRead(conversation.teamId !== "__local__");
        const seeded: Record<string, string> = {};
        for (const message of loaded) {
          if (
            message.role === "agent" &&
            message.status === "streaming" &&
            message.agentId
          ) {
            seeded[message.agentId] = "thinking";
          }
        }
        setAgentStatuses(seeded);
        const [team, agents] = await Promise.all([
          TeamService.GetTeam(conversation.teamId).catch(() => null),
          AgentService.ListAgents().catch(() => [] as Agent[]),
        ]);
        if (cancelled) return;
        const memberIDs = new Set(team?.memberIds ?? []);
        const rows = (agents ?? []).filter((agent) =>
          memberIDs.has(agent.id),
        );
        setTeamMembers(
          rows.map((agent) => ({
            id: agent.id,
            name: agent.name,
            role: agent.role,
            avatarPath: agent.avatarPath,
            enabled: agent.enabled,
          })),
        );
        setMembers(
          rows
            .filter((agent) => agent.enabled)
            .map((agent) => ({
              id: agent.id,
              name: agent.name,
              role: agent.role,
              avatarPath: agent.avatarPath,
            })),
        );
        if (conversation.teamId !== "__local__") {
          void ConversationService.MarkConversationRead(conversationID, 0)
            .then(() => refreshSidebar())
            .catch(() => {});
        }
      }
    }

    const timer = window.setTimeout(() => {
      if (cancelled) return;
      setLoading(true);
      setError("");
      setLoadedTitle("");
      setWorkspacePath(null);
      setMessages([]);
      setMembers([]);
      setTeamMembers([]);
      setAgentStatuses({});
      setStreamingIDs(new Set());
      setRoutingIDs(new Set());
      setLiveParts({});
      setLiveThinking({});
      setRunEnds({});
      setPendingConfirmations([]);
      setCanMarkRead(false);
      void load()
        .catch((cause) => {
          if (!cancelled) setError(errorText(cause));
        })
        .finally(() => {
          if (!cancelled) setLoading(false);
        });
    }, 0);

    return () => {
      cancelled = true;
      window.clearTimeout(timer);
    };
  }, [conversationID, refreshSidebar, membersVersion]);

  useEffect(() => {
    if (!conversationID) return;

    function matches(message: MessagePayload): boolean {
      return !message.conversationId || message.conversationId === conversationID;
    }

    const offCreated = onMessageCreated((payload) => {
      if (!matches(payload)) return;
      const message = toMessage(payload, conversationID);
      setMessages((previous) => upsert(previous, message));
      if (message.role === "agent" && message.status === "streaming") {
        setStreamingIDs((previous) => new Set(previous).add(message.id));
      }
      if (message.role === "agent" && canMarkRead) {
        void ConversationService.MarkConversationRead(conversationID, 0)
          .then(() => refreshSidebar())
          .catch(() => {});
      }
    });

    const offDelta = onMessageDelta(({ messageId, kind, delta }) => {
      if (kind === "thinking") {
        setLiveThinking((previous) => ({
          ...previous,
          [messageId]: (previous[messageId] ?? "") + delta,
        }));
        return;
      }
      setMessages((previous) =>
        previous.map((message) =>
          message.id === messageId
            ? { ...message, content: message.content + delta }
            : message,
        ),
      );
    });

    const offUpdated = onMessageUpdated((payload) => {
      if (!matches(payload)) return;
      const message = toMessage(payload, conversationID);
      setMessages((previous) => upsert(previous, message));
      setStreamingIDs((previous) => {
        if (message.role !== "agent") return previous;
        const next = new Set(previous);
        if (message.status === "streaming") next.add(message.id);
        else next.delete(message.id);
        return next;
      });
      if (message.role === "agent" && message.status === "streaming") {
        // A retry restarts the same message id; drop the previous run's state.
        setLiveParts((previous) => {
          if (!(message.id in previous)) return previous;
          const next = { ...previous };
          delete next[message.id];
          return next;
        });
        setRunEnds((previous) => {
          if (!(message.id in previous)) return previous;
          const next = { ...previous };
          delete next[message.id];
          return next;
        });
        setLiveThinking((previous) => {
          if (!(message.id in previous)) return previous;
          const next = { ...previous };
          delete next[message.id];
          return next;
        });
      }
      if (message.role === "agent" && message.status !== "streaming") {
        setRunEnds((previous) =>
          previous[message.id] !== undefined
            ? previous
            : { ...previous, [message.id]: Date.now() },
        );
        setLiveThinking((previous) => {
          if (!(message.id in previous)) return previous;
          const next = { ...previous };
          delete next[message.id];
          return next;
        });
      }
      if (message.role === "agent" && message.status !== "streaming" && canMarkRead) {
        void ConversationService.MarkConversationRead(conversationID, 0)
          .then(() => refreshSidebar())
          .catch(() => {});
      }
    });

    const offDeleted = onMessageDeleted((messageId) => {
      setMessages((previous) =>
        previous.filter((message) => message.id !== messageId),
      );
      setStreamingIDs((previous) => {
        const next = new Set(previous);
        next.delete(messageId);
        return next;
      });
      setLiveParts((previous) => {
        if (!(messageId in previous)) return previous;
        const next = { ...previous };
        delete next[messageId];
        return next;
      });
      setLiveThinking((previous) => {
        if (!(messageId in previous)) return previous;
        const next = { ...previous };
        delete next[messageId];
        return next;
      });
      setRunEnds((previous) => {
        if (!(messageId in previous)) return previous;
        const next = { ...previous };
        delete next[messageId];
        return next;
      });
    });

    const offPart = onMessagePart(({ messageId, part }) => {
      const stamp = Date.now();
      setLiveParts((previous) => {
        const list = [...(previous[messageId] ?? [])];
        if (part.type === "toolCall") {
          list.push({ ...part, startedAt: stamp });
        } else if (part.type === "toolResult") {
          const index = list.findIndex(
            (existing) =>
              existing.type === "toolCall" &&
              existing.id !== undefined &&
              existing.id === part.id,
          );
          if (index >= 0) list[index] = { ...list[index], endedAt: stamp };
          list.push({ ...part, endedAt: stamp });
        } else {
          list.push(part);
        }
        return { ...previous, [messageId]: list };
      });
    });

    const offUsage = onUsage((event) => {
      if (event.conversationId !== conversationID) return;
      setUsageRefresh((current) => current + 1);
    });

    const offStatus = onAgentStatus((event) => {
      if (event.conversationId && event.conversationId !== conversationID) {
        return;
      }
      setAgentStatuses((previous) => ({
        ...previous,
        [event.agentId]: event.status,
      }));
    });

    const offRouting = onRouting((event) => {
      if (event.conversationId !== conversationID) return;
      setRoutingIDs((previous) => {
        const next = new Set(previous);
        if (event.status === "started") next.add(event.userMessageId);
        else next.delete(event.userMessageId);
        return next;
      });
      if (event.status === "started") return;
      const route: MessageRoute = {
        action: event.action ?? "answer",
        targets: event.targets ?? undefined,
        reason: event.reason ?? "",
        fallback: event.fallback ?? false,
        rerouted: event.rerouted ?? false,
      };
      setMessages((previous) =>
        previous.map((message) =>
          message.id === event.userMessageId
            ? { ...message, route }
            : message,
        ),
      );
    });

    const offConfirmation = onToolConfirmation((event) => {
      if (event.conversationId !== conversationID) return;
      setPendingConfirmations((previous) =>
        previous.some(
          (pending) =>
            pending.agentId === event.agentId &&
            pending.messageId === event.messageId,
        )
          ? previous
          : [...previous, { ...event, agentName: agentName(event.agentId) }],
      );
    });

    const offError = onConversationError((event) => {
      if (event.conversationId && event.conversationId !== conversationID) {
        return;
      }
      setError(event.message);
    });

    return () => {
      offCreated();
      offDelta();
      offUpdated();
      offDeleted();
      offPart();
      offUsage();
      offStatus();
      offRouting();
      offConfirmation();
      offError();
    };
    // agentName only changes with members, which is captured per render.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [conversationID, memberByID, refreshSidebar, canMarkRead]);

  async function send(text: string, mentionIDs: string[]) {
    if (!conversationID) {
      // The composer keeps the draft until a conversation is ready.
      throw new Error("conversation is not ready");
    }
    setError("");
    try {
      await ChatService.SendMessage(conversationID, text, mentionIDs);
    } catch (cause) {
      setError(errorText(cause));
      throw cause;
    }
  }

  async function stop(messageID: string) {
    try {
      await ChatService.StopMessage(messageID);
    } catch (cause) {
      setError(errorText(cause));
    }
  }

  async function retry(messageID: string) {
    setError("");
    try {
      await ChatService.RetryMessage(messageID);
    } catch (cause) {
      setError(errorText(cause));
    }
  }

  async function resend(messageID: string) {
    setError("");
    try {
      await ChatService.ResendMessage(messageID);
    } catch (cause) {
      setError(errorText(cause));
    }
  }

  async function remove(messageID: string) {
    setError("");
    try {
      await ChatService.DeleteMessage(messageID);
      setMessages((previous) =>
        previous.filter((message) => message.id !== messageID),
      );
    } catch (cause) {
      setError(errorText(cause));
    }
  }

  async function reroute(messageID: string, targetAgentID: string) {
    setError("");
    try {
      await ChatService.RerouteMessage(messageID, targetAgentID);
    } catch (cause) {
      setError(errorText(cause));
    }
  }

  async function resolveConfirmation(allow: boolean) {
    const pending = pendingConfirmations[0];
    if (!pending) return;
    setPendingConfirmations((previous) => previous.slice(1));
    try {
      await ChatService.ConfirmTools(
        pending.conversationId,
        pending.agentId,
        allow,
      );
    } catch (cause) {
      setError(errorText(cause));
    }
  }

  function refreshMembers() {
    setMembersVersion((version) => version + 1);
  }

  return {
    title,
    workspacePath,
    messages,
    members,
    teamMembers,
    agentStatuses,
    membersVersion,
    loading,
    error,
    dismissError: () => setError(""),
    streamingIDs,
    routingIDs,
    liveParts,
    liveThinking,
    runEnds,
    usageRefresh,
    pendingConfirmations,
    agentName,
    agentAvatar,
    send,
    stop,
    retry,
    resend,
    remove,
    reroute,
    resolveConfirmation,
    refreshMembers,
  };
}
