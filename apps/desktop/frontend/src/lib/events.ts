import { Events } from "@wailsio/runtime";

export type MessagePayload = {
  id: string;
  role: "user" | "agent" | "system";
  content: string;
  status: string;
  error?: string;
  agentId?: string;
  seq?: number;
  createdAt?: string;
};

export type DeltaPayload = {
  messageId: string;
  kind: string;
  delta: string;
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
