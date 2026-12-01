import type { Dispatch, SetStateAction } from "react";
import * as ChatService from "../../../bindings/github.com/lxqddd/ATeam/internal/chat/chatservice";
import type { Message } from "../../../bindings/github.com/lxqddd/ATeam/internal/chat/models";
import { errorText } from "./messageUtils";
import type { PendingConfirmation } from "./types";

interface ChatActionsOptions {
  conversationID: string;
  setMessages: Dispatch<SetStateAction<Message[]>>;
  setError: Dispatch<SetStateAction<string>>;
  pendingConfirmations: PendingConfirmation[];
  setPendingConfirmations: Dispatch<SetStateAction<PendingConfirmation[]>>;
}

/** Message actions for the session: send, stop, retry, resend, delete, reroute. */
export function useChatActions({
  conversationID,
  setMessages,
  setError,
  pendingConfirmations,
  setPendingConfirmations,
}: ChatActionsOptions) {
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

  return { send, stop, retry, resend, remove, reroute, resolveConfirmation };
}
