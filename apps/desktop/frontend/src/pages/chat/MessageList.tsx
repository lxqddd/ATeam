import { useEffect, useRef } from "react";
import { useVirtualizer } from "@tanstack/react-virtual";
import type { Message } from "../../../bindings/github.com/lxqddd/ATeam/internal/chat/models";
import type { MessagePart } from "../../lib/events";
import { useI18n } from "../../lib/useI18n";
import { useTranscriptView } from "../../lib/useTranscriptView";
import { GettingStarted } from "./GettingStarted";
import { MessageRow } from "./MessageRow";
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
  const { t } = useI18n();
  const transcriptView = useTranscriptView(conversationID);

  const listRef = useRef<HTMLDivElement>(null);
  const virtualized = messages.length > VIRTUAL_SCROLL_THRESHOLD;
  // TanStack Virtual returns non-memoizable functions by design; skipping
  // compiler memoization for this component is the supported behavior.
  // eslint-disable-next-line react-hooks/incompatible-library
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

  function renderRow(message: Message) {
    return (
      <MessageRow
        key={message.id}
        message={message}
        view={transcriptView.view}
        members={members}
        agentName={agentName}
        agentAvatar={agentAvatar}
        streamingIDs={streamingIDs}
        routingIDs={routingIDs}
        liveParts={liveParts}
        liveThinking={liveThinking}
        runEnds={runEnds}
        rerouteFor={rerouteFor}
        lastUserMessageID={lastUserMessageID}
        onToggleReroute={onToggleReroute}
        onStop={onStop}
        onRetry={onRetry}
        onResend={onResend}
        onRemove={onRemove}
        onReroute={onReroute}
      />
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
                {renderRow(message)}
              </div>
            );
          })}
        </div>
      ) : (
        <div className="space-y-4">
          {messages.map(renderRow)}
        </div>
      )}
    </div>
  );
}
