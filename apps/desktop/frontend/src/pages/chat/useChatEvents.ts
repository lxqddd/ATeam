import { useEffect } from "react";
import type { Dispatch, SetStateAction } from "react";
import * as ConversationService from "../../../bindings/github.com/lxqddd/ATeam/internal/api/conversationservice";
import type {
  Message,
  MessageRoute,
} from "../../../bindings/github.com/lxqddd/ATeam/internal/chat/models";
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
import { agentDisplayName, toMessage, upsert } from "./messageUtils";
import type { Member, PendingConfirmation } from "./types";

interface ChatEventsOptions {
  conversationID: string;
  memberByID: Map<string, Member>;
  canMarkRead: boolean;
  refreshSidebar: () => void;
  setMessages: Dispatch<SetStateAction<Message[]>>;
  setStreamingIDs: Dispatch<SetStateAction<Set<string>>>;
  setLiveThinking: Dispatch<SetStateAction<Record<string, string>>>;
  setLiveParts: Dispatch<SetStateAction<Record<string, MessagePart[]>>>;
  setRunEnds: Dispatch<SetStateAction<Record<string, number>>>;
  setUsageRefresh: Dispatch<SetStateAction<number>>;
  setAgentStatuses: Dispatch<SetStateAction<Record<string, string>>>;
  setRoutingIDs: Dispatch<SetStateAction<Set<string>>>;
  setPendingConfirmations: Dispatch<SetStateAction<PendingConfirmation[]>>;
  setError: Dispatch<SetStateAction<string>>;
}

/** Subscribes the session to its conversation's backend events. */

// markReadWindowMs coalesces read reports and sidebar refreshes: a multi-agent
// round creates and completes several replies in a burst, and each report used
// to refetch the whole conversation list.
const markReadWindowMs = 250;
export function useChatEvents({
  conversationID,
  memberByID,
  canMarkRead,
  refreshSidebar,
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
}: ChatEventsOptions) {
  const { t } = useI18n();

  useEffect(() => {
    if (!conversationID) return;

    let markReadTimer: number | null = null;
    const markReadNow = () => {
      void ConversationService.MarkConversationRead(conversationID, 0)
        .then(() => refreshSidebar())
        .catch(() => {});
    };
    const requestMarkRead = () => {
      if (!canMarkRead || markReadTimer !== null) return;
      markReadTimer = window.setTimeout(() => {
        markReadTimer = null;
        markReadNow();
      }, markReadWindowMs);
    };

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
      if (message.role === "agent") {
        requestMarkRead();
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
      if (message.role === "agent" && message.status !== "streaming") {
        requestMarkRead();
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
          : [
              ...previous,
              {
                ...event,
                agentName: agentDisplayName(memberByID, event.agentId, t),
              },
            ],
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
      // Flush a read report that has not fired yet, so switching
      // conversations or unmounting never strands an unread badge.
      if (markReadTimer !== null) {
        window.clearTimeout(markReadTimer);
        markReadTimer = null;
        markReadNow();
      }
    };
  }, [
    conversationID,
    memberByID,
    refreshSidebar,
    canMarkRead,
    t,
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
  ]);
}
