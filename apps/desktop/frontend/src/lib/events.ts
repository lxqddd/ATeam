import { Events } from "@wailsio/runtime";

export type MessagePayload = {
  id: string;
  conversationId?: string;
  role: "user" | "agent" | "system";
  content: string;
  status: string;
  error?: string;
  agentId?: string;
  seq?: number;
  createdAt?: string;
};

export type DeltaPayload = {
  conversationId?: string;
  messageId: string;
  kind: string;
  delta: string;
};

export type RoutingPayload = {
  conversationId: string;
  userMessageId: string;
  status: string;
  action?: string;
  targets?: string[] | null;
  reason?: string;
  fallback?: boolean;
  rerouted?: boolean;
};

export type ToolConfirmationPayload = {
  conversationId: string;
  agentId: string;
  messageId: string;
};

export type MessagePart = {
  type: string;
  id?: string;
  text?: string;
  name?: string;
  arguments?: unknown;
  content?: string;
  isError?: boolean;
  /** Client-side tool start/end times; only live events carry them, persisted parts do not. */
  startedAt?: number;
  endedAt?: number;
};

export type MessagePartPayload = {
  messageId: string;
  part: MessagePart;
};

export type UsagePayload = {
  conversationId: string;
  agentId: string;
};

export type ErrorPayload = {
  conversationId?: string;
  messageId?: string;
  code?: string;
  message: string;
};

type Unsubscribe = () => void;

export function onMessageCreated(
  cb: (message: MessagePayload) => void,
): Unsubscribe {
  return Events.On("conversation:message-created", (event) => {
    cb(event.data as MessagePayload);
  });
}

export function onMessageDelta(cb: (delta: DeltaPayload) => void): Unsubscribe {
  return Events.On("conversation:message-delta", (event) => {
    cb(event.data as DeltaPayload);
  });
}

export function onMessageUpdated(
  cb: (message: MessagePayload) => void,
): Unsubscribe {
  return Events.On("conversation:message-updated", (event) => {
    cb(event.data as MessagePayload);
  });
}

export function onMessageDeleted(
  cb: (messageId: string) => void,
): Unsubscribe {
  return Events.On("conversation:message-deleted", (event) => {
    const payload = event.data as { messageId?: string };
    if (payload?.messageId) cb(payload.messageId);
  });
}

export function onRouting(cb: (event: RoutingPayload) => void): Unsubscribe {
  return Events.On("conversation:routing", (event) => {
    cb(event.data as RoutingPayload);
  });
}

export function onToolConfirmation(
  cb: (event: ToolConfirmationPayload) => void,
): Unsubscribe {
  return Events.On("conversation:tool-confirmation", (event) => {
    cb(event.data as ToolConfirmationPayload);
  });
}

export function onMessagePart(
  cb: (event: MessagePartPayload) => void,
): Unsubscribe {
  return Events.On("conversation:message-part", (event) => {
    cb(event.data as MessagePartPayload);
  });
}

export function onUsage(cb: (event: UsagePayload) => void): Unsubscribe {
  return Events.On("conversation:usage", (event) => {
    cb(event.data as UsagePayload);
  });
}

export function onConversationError(
  cb: (event: ErrorPayload) => void,
): Unsubscribe {
  return Events.On("conversation:error", (event) => {
    cb(event.data as ErrorPayload);
  });
}

export type AgentStatusPayload = {
  conversationId: string;
  agentId: string;
  status: string;
};

export function onAgentStatus(
  cb: (event: AgentStatusPayload) => void,
): Unsubscribe {
  return Events.On("conversation:agent-status", (event) => {
    cb(event.data as AgentStatusPayload);
  });
}

export type UnreadPayload = {
  conversationId: string;
  count: number;
};

export function onUnread(cb: (event: UnreadPayload) => void): Unsubscribe {
  return Events.On("conversation:unread", (event) => {
    cb(event.data as UnreadPayload);
  });
}
