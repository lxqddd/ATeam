import { useEffect, useState } from "react";
import { Send, Square, Trash2 } from "lucide-react";
import { Link } from "react-router-dom";
import {
  DeleteMessage,
  GetMessages,
  SendMessage,
  StopMessage,
} from "../../../bindings/github.com/lxqddd/ATeam/internal/api/chatservice";
import type { Message } from "../../../bindings/github.com/lxqddd/ATeam/internal/api/models";
import {
  onMessageCreated,
  onMessageDelta,
  onMessageUpdated,
  type MessagePayload,
} from "../../lib/events";
import { useSettingsStore } from "../../stores/settings";

function toPayload(message: Message): MessagePayload {
  return {
    id: message.id,
    role: message.role as MessagePayload["role"],
    content: message.content,
    status: message.status,
    error: message.error,
    agentId: message.agentId,
    seq: message.seq,
    createdAt: message.createdAt,
  };
}

export function ChatPage() {
  const [messages, setMessages] = useState<MessagePayload[]>([]);
  const [draft, setDraft] = useState("");
  const [streamingID, setStreamingID] = useState<string | null>(null);
  const [error, setError] = useState("");
  const settings = useSettingsStore((s) => s.settings);
  const settingsLoaded = useSettingsStore((s) => s.loaded);
  const needsLeadModel = settingsLoaded && !settings?.leadModelId;

  useEffect(() => {
    let cancelled = false;

    GetMessages()
      .then((rows) => {
        if (cancelled) return;
        setMessages((prev) => {
          const persisted = (rows ?? []).map(toPayload);
          const persistedIds = new Set(persisted.map((message) => message.id));
          return [
            ...persisted,
            ...prev.filter((message) => !persistedIds.has(message.id)),
          ].sort((a, b) => (a.seq ?? 0) - (b.seq ?? 0));
        });
      })
      .catch(() => {
        // Browser preview has no Wails runtime.
      });

    const offCreated = onMessageCreated((message) => {
      setMessages((prev) => [...prev, message]);
      if (message.role === "agent" && message.status === "streaming") {
        setStreamingID(message.id);
      }
    });
    const offDelta = onMessageDelta(({ messageId, delta }) => {
      setMessages((prev) =>
        prev.map((message) =>
          message.id === messageId
            ? { ...message, content: message.content + delta }
            : message,
        ),
      );
    });
    const offUpdated = onMessageUpdated((updated) => {
      setMessages((prev) =>
        prev.map((message) => (message.id === updated.id ? updated : message)),
      );
      if (updated.role === "agent" && updated.status !== "streaming") {
        setStreamingID((current) => (current === updated.id ? null : current));
      }
    });

    return () => {
      cancelled = true;
      offCreated();
      offDelta();
      offUpdated();
    };
  }, []);

  async function submit() {
    const text = draft.trim();
    if (!text || streamingID || needsLeadModel) return;
    setDraft("");
    setError("");
    try {
      await SendMessage(text);
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : String(cause));
    }
  }

  async function stop() {
    if (!streamingID) return;
    try {
      await StopMessage(streamingID);
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : String(cause));
    }
  }

  async function remove(id: string) {
    try {
      await DeleteMessage(id);
      setMessages((prev) => prev.filter((message) => message.id !== id));
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : String(cause));
    }
  }

  return (
    <div className="flex h-full flex-col">
      <div className="flex-1 space-y-3 overflow-y-auto p-6">
        {messages.length === 0 && (
          <div className="flex h-full flex-col items-center justify-center gap-2 text-center">
            <h1 className="text-lg font-semibold">Team 会话</h1>
            <p className="max-w-sm text-sm text-ink-muted">
              发送一条消息，假 Agent 会流式回复；M2 接入真实 pi 运行时与团队路由。
            </p>
          </div>
        )}

        {messages.map((message) => (
          <div
            key={message.id}
            className={
              message.role === "user"
                ? "ml-auto max-w-[70%] rounded-lg bg-[var(--cd-color-user-msg)] px-3 py-2 text-[13px] text-ink"
                : "max-w-[80%] rounded-lg bg-sunken px-3 py-2 text-[13px] text-ink"
            }
          >
            {message.role === "agent" && (
              <div className="mb-1 text-[11px] font-medium text-ink-subtle">
                Agent
              </div>
            )}
            <div className="whitespace-pre-wrap">
              {message.content}
              {message.status === "streaming" && (
                <span className="ml-0.5 inline-block animate-pulse">▍</span>
              )}
            </div>
            {message.error && (
              <div className="mt-1 text-[11px] text-danger">{message.error}</div>
            )}
            <button
              type="button"
              aria-label="删除消息"
              className="mt-1 flex items-center gap-1 text-[11px] text-ink-subtle hover:text-danger"
              onClick={() => void remove(message.id)}
            >
              <Trash2 size={12} />
              删除
            </button>
          </div>
        ))}
      </div>

      <div className="border-t border-line-subtle p-3">
        {error && <div className="mb-2 text-[12px] text-danger">{error}</div>}
        {needsLeadModel ? (
          <div className="rounded-lg border border-[var(--cd-color-warning-border)] bg-[var(--cd-color-warning-soft)] px-3 py-2 text-[12px] text-[var(--cd-color-warning)]">
            先配置主 Agent 模型才能开始会话。
            <Link to="/settings" className="ml-1 underline">
              去设置
            </Link>
          </div>
        ) : (
          <div className="flex items-end gap-2 rounded-lg border border-line bg-raised p-2">
          <textarea
            className="max-h-40 min-h-9 flex-1 resize-none bg-transparent px-1 py-1.5 text-[13px] text-ink outline-none placeholder:text-ink-subtle"
            placeholder="发消息，输入 @ 指定 Agent（M2 启用）"
            value={draft}
            onChange={(event) => setDraft(event.target.value)}
            onKeyDown={(event) => {
              if (event.key === "Enter" && !event.shiftKey) {
                event.preventDefault();
                void submit();
              }
            }}
          />
          {streamingID ? (
            <button
              type="button"
              aria-label="停止"
              className="grid size-8 place-items-center rounded-md border border-line text-ink-muted hover:bg-[var(--cd-color-nav-bg)]"
              onClick={() => void stop()}
            >
              <Square size={14} />
            </button>
          ) : (
            <button
              type="button"
              aria-label="发送"
              disabled={!draft.trim()}
              className="grid size-8 place-items-center rounded-md bg-accent text-[var(--cd-color-text-on-accent)] disabled:opacity-40"
              onClick={() => void submit()}
            >
              <Send size={15} />
            </button>
          )}
        </div>
        )}
      </div>
    </div>
  );
}
