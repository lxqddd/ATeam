import { useEffect, useRef } from "react";
import { useVirtualizer } from "@tanstack/react-virtual";
import { RotateCcw, Square, Trash2 } from "lucide-react";
import type { Message } from "../../../bindings/github.com/lxqddd/ATeam/internal/chat/models";
import type { MessagePart } from "../../lib/events";
import {
  formatCompactNumber,
  formatCost as formatCurrency,
} from "../../lib/format";
import { useI18n } from "../../lib/useI18n";
import { useTranscriptView } from "../../lib/useTranscriptView";
import { AgentAvatar } from "./AgentAvatar";
import { GettingStarted } from "./GettingStarted";
import { Collapsible, CopyButton, Markdown } from "./Markdown";
import {
  LEAD_AGENT_ID,
  parseTimestamp,
  thinkingFromMessage,
  toolPartsFromMessage,
} from "./messageUtils";
import { RunActivity, StreamingStatus } from "./RunActivity";
import { mergeToolParts, pairToolParts } from "./toolParts";
import type { Member } from "./types";

const VIRTUAL_SCROLL_THRESHOLD = 300;
const VIRTUAL_ROW_ESTIMATE = 120;

export function MessageList({
  conversationID,
  messages,
  loading,
  members,
  agentName,
  agentAvatar,
  streamingIDs,
  routingIDs,
  liveParts,
  liveThinking,
  runEnds,
  rerouteFor,
  lastUserMessageID,
  onToggleReroute,
  onStop,
  onRetry,
  onResend,
  onRemove,
  onReroute,
  onOpenSetup,
}: {
  conversationID: string;
  messages: Message[];
  loading: boolean;
  members: Member[];
  agentName: (agentID?: string) => string;
  agentAvatar: (agentID?: string) => string | undefined;
  streamingIDs: Set<string>;
  routingIDs: Set<string>;
  liveParts: Record<string, MessagePart[]>;
  liveThinking: Record<string, string>;
  runEnds: Record<string, number>;
  rerouteFor: string | null;
  lastUserMessageID?: string;
  onToggleReroute: (messageID: string) => void;
  onStop: (messageID: string) => void;
  onRetry: (messageID: string) => void;
  onResend: (messageID: string) => void;
  onRemove: (messageID: string) => void;
  onReroute: (messageID: string, agentID: string) => void;
  onOpenSetup: (view: "teams" | "conversation") => void;
}) {
  const { t, locale } = useI18n();
  const transcriptView = useTranscriptView(conversationID);

  const listRef = useRef<HTMLDivElement>(null);
  const virtualized = messages.length > VIRTUAL_SCROLL_THRESHOLD;
  const rowVirtualizer = useVirtualizer({
    count: virtualized ? messages.length : 0,
    getScrollElement: () => listRef.current,
    estimateSize: () => VIRTUAL_ROW_ESTIMATE,
    overscan: 8,
    getItemKey: (index) => messages[index]?.id ?? index,
  });

  useEffect(() => {
    const list = listRef.current;
    if (!list) return;
    if (virtualized) {
      rowVirtualizer.scrollToIndex(messages.length - 1, { align: "end" });
      return;
    }
    list.scrollTop = list.scrollHeight;
  }, [messages.length, routingIDs, virtualized, rowVirtualizer]);

  function routeBar(message: Message) {
    const routing = routingIDs.has(message.id);
    if (!message.route && !routing) return null;
    let label = "";
    if (routing) {
      label = t("chat.routing");
    } else if (message.route) {
      const targets = message.route.targets ?? [];
      label =
        message.route.action === "answer"
          ? t("chat.route.answer")
          : t("chat.route.delegate", {
              targets: targets.map((id) => agentName(id)).join(", "),
            });
      if (message.route.fallback) label = t("chat.route.fallback");
      if (message.route.rerouted) {
        label = t("chat.route.rerouted", { label });
      }
      if (message.route.reason) label = `${label} · ${message.route.reason}`;
    }
    const reroutable =
      !routing &&
      members.length > 0 &&
      streamingIDs.size > 0 &&
      message.id === lastUserMessageID;

    return (
      <div className="mt-1 flex flex-wrap items-center justify-end gap-2 text-[11px] text-ink-subtle">
        <span className={routing ? "animate-pulse" : ""}>{label}</span>
        {reroutable && (
          <button
            type="button"
            className="rounded border border-line px-1.5 py-0.5 text-[11px] text-ink-muted hover:bg-[var(--cd-color-nav-bg)]"
            onClick={() => onToggleReroute(message.id)}
          >
            {t("chat.route.reroute")}
          </button>
        )}
      </div>
    );
  }

  function activityFor(message: Message) {
    const thinking = [
      thinkingFromMessage(message),
      liveThinking[message.id] ?? "",
    ]
      .filter(Boolean)
      .join("");
    const pairs = pairToolParts(
      mergeToolParts(toolPartsFromMessage(message), liveParts[message.id] ?? []),
    );
    return { thinking, pairs };
  }

  function renderAgentMessage(message: Message) {
    const streaming = message.status === "streaming";
    const hasText = message.content.trim() !== "";
    const { thinking, pairs } = activityFor(message);
    const hasRunningCall = pairs.some((pair) => !pair.result);
    const thinkingLive = streaming && !hasText && !hasRunningCall;
    const hasSteps = thinking.trim() !== "" || pairs.length > 0;

    return (
      <div key={message.id} className="group flex items-start gap-2">
        <AgentAvatar
          name={agentName(message.agentId)}
          avatarPath={agentAvatar(message.agentId)}
        />
        <div className="min-w-0 flex-1">
          <div className="mb-1 flex items-center gap-2 text-[11px] text-ink-subtle">
            <span className="font-medium text-ink-muted">
              {agentName(message.agentId)}
            </span>
          </div>
          <div className="space-y-2">
            <RunActivity
              thinking={thinking}
              thinkingLive={thinkingLive}
              pairs={pairs}
              streaming={streaming}
              startedAt={parseTimestamp(message.createdAt)}
              endedAt={runEnds[message.id]}
              hasText={hasText}
              view={transcriptView.view}
            />
            {hasText && (
              <Collapsible content={message.content}>
                <Markdown content={message.content} />
              </Collapsible>
            )}
            {streaming &&
              (transcriptView.view !== "minimal" || !hasSteps) && (
                <StreamingStatus
                  thinking={thinking}
                  pairs={pairs}
                  streaming={streaming}
                  startedAt={parseTimestamp(message.createdAt)}
                  hasText={hasText}
                />
              )}
            {message.error && (
              <div className="text-[11px] text-danger">{message.error}</div>
            )}
          </div>
          <div className="mt-1 flex flex-wrap items-center gap-2 text-[11px] text-ink-subtle opacity-0 transition-opacity focus-within:opacity-100 group-hover:opacity-100">
            {streaming && (
              <button
                type="button"
                aria-label={t("chat.stop")}
                className="flex items-center gap-1 hover:text-ink"
                onClick={() => onStop(message.id)}
              >
                <Square size={12} />
                {t("chat.stop")}
              </button>
            )}
            {(message.status === "error" || message.status === "stopped") &&
              message.agentId && (
                <button
                  type="button"
                  aria-label={t("chat.retry")}
                  className="flex items-center gap-1 hover:text-ink"
                  onClick={() => onRetry(message.id)}
                >
                  <RotateCcw size={12} />
                  {t("chat.retry")}
                </button>
              )}
            <CopyButton text={message.content} />
            {message.usage && (
              <span className="text-[10px] text-ink-subtle">
                {formatCompactNumber(message.usage.total, locale)} tokens ·{" "}
                {formatCurrency(message.usage.cost, locale)}
              </span>
            )}
            {message.status !== "streaming" && (
              <button
                type="button"
                aria-label={t("chat.delete")}
                className="flex items-center gap-1 hover:text-danger"
                onClick={() => onRemove(message.id)}
              >
                <Trash2 size={12} />
                {t("common.delete")}
              </button>
            )}
          </div>
        </div>
      </div>
    );
  }

  function renderMessage(message: Message) {
    if (message.role !== "user") return renderAgentMessage(message);
    return (
      <div key={message.id} className="flex flex-col items-end gap-1">
        <div className="max-w-[min(640px,82%)] rounded-[14px_14px_4px_14px] bg-[var(--cd-chat-user-bg)] px-3.5 py-2 text-[14px] leading-[22px] text-ink">
          <Collapsible content={message.content}>
            <div className="whitespace-pre-wrap break-words">
              {message.content}
            </div>
          </Collapsible>
          {message.status === "pending" && (
            <div className="mt-1 text-[11px] text-ink-subtle">
              {t("chat.queued")}
            </div>
          )}
          {message.status === "error" && message.error && (
            <div className="mt-1 text-[11px] text-danger">{message.error}</div>
          )}
        </div>
        {routeBar(message)}
        {rerouteFor === message.id && (
          <div className="flex max-w-[70%] flex-wrap justify-end gap-1">
            {members.map((member) => (
              <button
                key={member.id}
                type="button"
                className="rounded border border-line px-2 py-1 text-[11px] text-ink-muted hover:bg-[var(--cd-color-nav-bg)]"
                onClick={() => onReroute(message.id, member.id)}
              >
                {member.name}
              </button>
            ))}
            <button
              type="button"
              className="rounded border border-line px-2 py-1 text-[11px] text-ink-muted hover:bg-[var(--cd-color-nav-bg)]"
              onClick={() => onReroute(message.id, LEAD_AGENT_ID)}
            >
              {t("chat.route.lead")}
            </button>
          </div>
        )}
        {message.status !== "streaming" && (
          <div className="flex items-center gap-3 text-[11px] text-ink-subtle">
            {message.status === "error" && (
              <button
                type="button"
                aria-label={t("chat.resend")}
                className="flex items-center gap-1 hover:text-ink"
                onClick={() => onResend(message.id)}
              >
                <RotateCcw size={12} />
                {t("chat.resend")}
              </button>
            )}
            <CopyButton text={message.content} />
            <button
              type="button"
              aria-label={t("chat.delete")}
              className="flex items-center gap-1 hover:text-danger"
              onClick={() => onRemove(message.id)}
            >
              <Trash2 size={12} />
              {t("common.delete")}
            </button>
          </div>
        )}
      </div>
    );
  }

  return (
    <div
      ref={listRef}
      data-testid="message-list"
      data-virtualized={virtualized ? "true" : undefined}
      className="flex-1 overflow-y-auto px-6 py-4"
    >
      {loading && (
        <p className="text-center text-[12px] text-ink-subtle">
          {t("common.loading")}
        </p>
      )}
      {!loading && messages.length === 0 && (
        <GettingStarted
          onOpenTeams={() => onOpenSetup("teams")}
          onOpenConversation={() => onOpenSetup("conversation")}
        />
      )}

      {virtualized ? (
        <div
          className="relative w-full"
          style={{ height: rowVirtualizer.getTotalSize() }}
        >
          {rowVirtualizer.getVirtualItems().map((item) => {
            const message = messages[item.index];
            if (!message) return null;
            return (
              <div
                key={message.id}
                data-index={item.index}
                ref={rowVirtualizer.measureElement}
                className="absolute left-0 top-0 w-full pb-4"
                style={{ transform: `translateY(${item.start}px)` }}
              >
                {renderMessage(message)}
              </div>
            );
          })}
        </div>
      ) : (
        <div className="space-y-4">
          {messages.map((message) => renderMessage(message))}
        </div>
      )}
    </div>
  );
}
