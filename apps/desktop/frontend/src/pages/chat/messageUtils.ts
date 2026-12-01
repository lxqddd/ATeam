import type { Message } from "../../../bindings/github.com/lxqddd/ATeam/internal/chat/models";
import type { MessagePart, MessagePayload } from "../../lib/events";
import type { Member } from "./types";

export const LEAD_AGENT_ID = "__lead__";
export const FALLBACK_CONVERSATION_ID = "__default__";

export function errorText(cause: unknown): string {
  return cause instanceof Error ? cause.message : String(cause);
}

/** Display name for an agent id: the lead or an unknown id falls back. */
export function agentDisplayName(
  memberByID: Map<string, Member>,
  agentID: string | undefined,
  t: (key: string) => string,
): string {
  if (!agentID || agentID === LEAD_AGENT_ID) return t("chat.route.lead");
  return memberByID.get(agentID)?.name ?? t("chat.unknownMember");
}

export function parseTimestamp(value?: string): number | undefined {
  if (!value) return undefined;
  const parsed = Date.parse(value);
  return Number.isFinite(parsed) ? parsed : undefined;
}

export function toMessage(
  payload: MessagePayload,
  conversationID: string,
): Message {
  return {
    id: payload.id,
    conversationId: payload.conversationId ?? conversationID,
    role: payload.role,
    agentId: payload.agentId,
    content: payload.content,
    status: payload.status,
    error: payload.error,
    seq: payload.seq ?? 0,
    createdAt: payload.createdAt ?? "",
  };
}

export function upsert(previous: Message[], incoming: Message): Message[] {
  const index = previous.findIndex((message) => message.id === incoming.id);
  if (index < 0) {
    return [...previous, incoming].sort(
      (a, b) => (a.seq ?? 0) - (b.seq ?? 0),
    );
  }
  const next = [...previous];
  next[index] = {
    ...previous[index],
    ...incoming,
    route: incoming.route ?? previous[index].route,
  };
  return next;
}

export function toolPartsFromMessage(message: Message): MessagePart[] {
  if (!message.contentJson) return [];
  try {
    const parsed = JSON.parse(message.contentJson) as MessagePart[];
    if (!Array.isArray(parsed)) return [];
    return parsed.filter(
      (part) => part.type === "toolCall" || part.type === "toolResult",
    );
  } catch {
    return [];
  }
}

export function thinkingFromMessage(message: Message): string {
  if (!message.contentJson) return "";
  try {
    const parsed = JSON.parse(message.contentJson) as MessagePart[];
    if (!Array.isArray(parsed)) return "";
    return parsed
      .filter((part) => part.type === "thinking")
      .map((part) => part.content ?? "")
      .join("");
  } catch {
    return "";
  }
}
