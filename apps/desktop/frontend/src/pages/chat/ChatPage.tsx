import { useEffect, useMemo, useRef, useState } from "react";
import { useParams, Link, useNavigate } from "react-router-dom";
import { useVirtualizer } from "@tanstack/react-virtual";
import {
  AtSign,
  ChevronDown,
  ChevronLeft,
  ChevronRight,
  Eye,
  FolderOpen,
  Gauge,
  RotateCcw,
  Send,
  ShieldAlert,
  Square,
  Trash2,
  Users,
  Wrench,
  X,
} from "lucide-react";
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
  type ToolConfirmationPayload,
} from "../../lib/events";
import { formatCompactNumber, formatCost as formatCurrency } from "../../lib/format";
import { TRANSCRIPT_VIEWS, type TranscriptView } from "../../lib/transcriptView";
import { useI18n } from "../../lib/useI18n";
import { useTranscriptView } from "../../lib/useTranscriptView";
import { useSettingsStore } from "../../stores/settings";
import { useUiStore } from "../../stores/ui";
import { GettingStarted } from "./GettingStarted";
import {
  Collapsible,
  CopyButton,
  Markdown,
} from "./Markdown";
import { NewConversationDialog } from "./NewConversationDialog";
import { RunActivity, StreamingStatus } from "./RunActivity";
import { TeamsDialog } from "./TeamsDialog";
import { mergeToolParts, pairToolParts } from "./toolParts";
import { ToolLogsDialog } from "./ToolLogsDialog";
import { UsageDialog } from "./UsageDialog";

const LEAD_AGENT_ID = "__lead__";
const FALLBACK_CONVERSATION_ID = "__default__";
const VIRTUAL_SCROLL_THRESHOLD = 300;
const VIRTUAL_ROW_ESTIMATE = 120;

type Member = Pick<Agent, "id" | "name" | "role" | "avatarPath">;
type TeamMember = Member & { enabled: boolean };

const STATUS_DOT: Record<string, string> = {
  idle: "bg-[var(--cd-color-success)]",
  thinking: "bg-[var(--cd-color-warning)]",
  tool: "bg-[var(--cd-color-warning)]",
  error: "bg-[var(--cd-color-danger)]",
  disabled: "bg-[var(--cd-color-text-subtle)]",
};

type PendingConfirmation = ToolConfirmationPayload & { agentName: string };

function errorText(cause: unknown): string {
  return cause instanceof Error ? cause.message : String(cause);
}

function parseTimestamp(value?: string): number | undefined {
  if (!value) return undefined;
  const parsed = Date.parse(value);
  return Number.isFinite(parsed) ? parsed : undefined;
}

function toMessage(payload: MessagePayload, conversationID: string): Message {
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

function upsert(previous: Message[], incoming: Message): Message[] {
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

function toolPartsFromMessage(message: Message): MessagePart[] {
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

function thinkingFromMessage(message: Message): string {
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

function AgentAvatar({
  name,
  avatarPath,
  size = 28,
}: {
  name: string;
  avatarPath?: string;
  size?: number;
}) {
  if (avatarPath) {
    return (
      <img
        src={avatarPath}
        alt=""
        style={{ width: size, height: size }}
        className="shrink-0 rounded-full object-cover"
      />
    );
  }
  return (
    <span
      style={{ width: size, height: size }}
      className="grid shrink-0 place-items-center rounded-full bg-[var(--cd-color-accent-soft)] text-[11px] font-semibold text-accent-strong"
    >
      {name.slice(0, 1).toUpperCase() || "A"}
    </span>
  );
}

export function ChatPage() {
  const { t, locale } = useI18n();
  const params = useParams<{ conversationId?: string }>();
  const routeConversationID = params.conversationId;

  const [defaultConversationID, setDefaultConversationID] = useState("");
  const [title, setTitle] = useState("");
  const [workspacePath, setWorkspacePath] = useState<string | null>(null);
  const [messages, setMessages] = useState<Message[]>([]);
  const [members, setMembers] = useState<Member[]>([]);
  const [teamMembers, setTeamMembers] = useState<TeamMember[]>([]);
  const [agentStatuses, setAgentStatuses] = useState<Record<string, string>>(
    {},
  );
  const [membersVersion, setMembersVersion] = useState(0);
  const [draft, setDraft] = useState("");
  const [mentions, setMentions] = useState<Member[]>([]);
  const [mentionQuery, setMentionQuery] = useState<string | null>(null);
  const [rerouteFor, setRerouteFor] = useState<string | null>(null);
  const [loading, setLoading] = useState(true);
  const [sending, setSending] = useState(false);
  const [error, setError] = useState("");
  const [canMarkRead, setCanMarkRead] = useState(false);
  const [streamingIDs, setStreamingIDs] = useState<Set<string>>(new Set());
  const [routingIDs, setRoutingIDs] = useState<Set<string>>(new Set());
  const [liveParts, setLiveParts] = useState<Record<string, MessagePart[]>>({});
  const [liveThinking, setLiveThinking] = useState<Record<string, string>>({});
  const [runEnds, setRunEnds] = useState<Record<string, number>>({});
  const [toolLogsOpen, setToolLogsOpen] = useState(false);
  const [usageOpen, setUsageOpen] = useState(false);
  const [usageRefresh, setUsageRefresh] = useState(0);
  const [pendingConfirmations, setPendingConfirmations] = useState<
    PendingConfirmation[]
  >([]);

  const listRef = useRef<HTMLDivElement>(null);
  const inputRef = useRef<HTMLTextAreaElement>(null);

  const navigate = useNavigate();
  const settings = useSettingsStore((s) => s.settings);
  const settingsLoaded = useSettingsStore((s) => s.loaded);
  const needsLeadModel = settingsLoaded && !settings?.leadModelId;
  const setupDialog = useUiStore((s) => s.setupDialog);
  const openSetupDialog = useUiStore((s) => s.openSetupDialog);
  const closeSetupDialog = useUiStore((s) => s.closeSetupDialog);
  const refreshSidebar = useUiStore((s) => s.refreshSidebar);
  const teamPanelCollapsed = useUiStore((s) => s.teamPanelCollapsed);
  const toggleTeamPanel = useUiStore((s) => s.toggleTeamPanel);
  const lastRename = useUiStore((s) => s.lastRename);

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

  const conversationID = routeConversationID ?? defaultConversationID;
  const transcriptView = useTranscriptView(conversationID);

  useEffect(() => {
    if (lastRename && lastRename.id === conversationID) {
      setTitle(lastRename.title);
    }
  }, [lastRename, conversationID]);

  const virtualized = messages.length > VIRTUAL_SCROLL_THRESHOLD;
  const rowVirtualizer = useVirtualizer({
    count: virtualized ? messages.length : 0,
    getScrollElement: () => listRef.current,
    estimateSize: () => VIRTUAL_ROW_ESTIMATE,
    overscan: 8,
    getItemKey: (index) => messages[index]?.id ?? index,
  });

  useEffect(() => {
    if (routeConversationID) return;
    let cancelled = false;
    ChatService.DefaultConversationID()
      .then((id) => {
        if (!cancelled) {
          setDefaultConversationID(id || FALLBACK_CONVERSATION_ID);
        }
      })
      .catch(() => {
        if (!cancelled) setDefaultConversationID(FALLBACK_CONVERSATION_ID);
      });
    return () => {
      cancelled = true;
    };
  }, [routeConversationID]);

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
        setTitle(conversation.title ?? "");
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
      setTitle("");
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

  useEffect(() => {
    const list = listRef.current;
    if (!list) return;
    if (virtualized) {
      rowVirtualizer.scrollToIndex(messages.length - 1, { align: "end" });
      return;
    }
    list.scrollTop = list.scrollHeight;
  }, [messages.length, routingIDs, virtualized, rowVirtualizer]);

  const mentionMatches = useMemo(() => {
    if (mentionQuery === null) return [];
    const query = mentionQuery.trim().toLowerCase();
    return members.filter(
      (member) =>
        !mentions.some((selected) => selected.id === member.id) &&
        (query === "" || member.name.toLowerCase().includes(query)),
    );
  }, [mentionQuery, members, mentions]);

  function handleDraftChange(value: string) {
    setDraft(value);
    const match = /(^|\s)@([^\s@]*)$/.exec(value);
    if (match && members.length > 0) {
      setMentionQuery(match[2]);
    } else {
      setMentionQuery(null);
    }
  }

  function selectMention(member: Member) {
    const index = draft.lastIndexOf("@");
    const trimmed =
      index >= 0 ? draft.slice(0, index).trimEnd() : draft.trimEnd();
    setDraft(trimmed ? `${trimmed} ` : "");
    setMentions((previous) =>
      previous.some((selected) => selected.id === member.id)
        ? previous
        : [...previous, member],
    );
    setMentionQuery(null);
    inputRef.current?.focus();
  }

  function removeMention(memberID: string) {
    setMentions((previous) =>
      previous.filter((member) => member.id !== memberID),
    );
  }

  async function submit() {
    const text = draft.trim();
    if (!text || !conversationID || sending || needsLeadModel) return;
    setSending(true);
    setError("");
    try {
      await ChatService.SendMessage(
        conversationID,
        text,
        mentions.map((member) => member.id),
      );
      setDraft("");
      setMentions([]);
      setMentionQuery(null);
    } catch (cause) {
      setError(errorText(cause));
    } finally {
      setSending(false);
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
    setRerouteFor(null);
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
            onClick={() =>
              setRerouteFor((current) =>
                current === message.id ? null : message.id,
              )
            }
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
                onClick={() => void stop(message.id)}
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
                  onClick={() => void retry(message.id)}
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
                onClick={() => void remove(message.id)}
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
                onClick={() => void reroute(message.id, member.id)}
              >
                {member.name}
              </button>
            ))}
            <button
              type="button"
              className="rounded border border-line px-2 py-1 text-[11px] text-ink-muted hover:bg-[var(--cd-color-nav-bg)]"
              onClick={() => void reroute(message.id, LEAD_AGENT_ID)}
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
                onClick={() => void resend(message.id)}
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
              onClick={() => void remove(message.id)}
            >
              <Trash2 size={12} />
              {t("common.delete")}
            </button>
          </div>
        )}
      </div>
    );
  }

  const lastUserMessageID = [...messages]
    .reverse()
    .find((message) => message.role === "user")?.id;
  const pendingConfirmation = pendingConfirmations[0];

  return (
    <div className="flex h-full min-h-0">
      <div className="flex min-w-0 flex-1 flex-col">
        <header className="flex items-center justify-between border-b border-line-subtle px-6 py-3">
          <div className="min-w-0 flex-1">
            <h1 className="truncate text-[15px] font-semibold text-ink">
              {title ||
                (members.length > 0
                  ? t("chat.teamTitle")
                  : t("chat.defaultTitle"))}
            </h1>
            <div className="mt-0.5 flex min-w-0 flex-wrap items-center gap-x-2 gap-y-1 text-[11px] text-ink-subtle">
              <span className="shrink-0">
                {members.length > 0
                  ? t("chat.membersHint", { count: members.length })
                  : t("chat.leadOnly")}
              </span>
              {workspacePath !== null && (
                <span
                  className="inline-flex min-w-0 items-center gap-1"
                  title={workspacePath || t("chat.workspaceDefault")}
                  aria-label={`${t("chat.workspace")}: ${workspacePath || t("chat.workspaceDefault")}`}
                >
                  <FolderOpen size={11} className="shrink-0" />
                  <span
                    className={
                      workspacePath ? "truncate font-mono" : "truncate"
                    }
                  >
                    {workspacePath || t("chat.workspaceDefault")}
                  </span>
                </span>
              )}
            </div>
          </div>
          <div className="flex shrink-0 items-center gap-2 whitespace-nowrap">
            {members.length > 0 && (
              <div className="flex items-center -space-x-1.5">
                {members.slice(0, 6).map((member) => (
                  <span key={member.id} title={member.name}>
                    <AgentAvatar
                      name={member.name}
                      avatarPath={member.avatarPath}
                      size={24}
                    />
                  </span>
                ))}
              </div>
            )}
            <label
              className="flex items-center gap-1 rounded-md border border-line px-2 py-1 text-[11px] text-ink-muted hover:bg-[var(--cd-color-nav-bg)]"
              title={
                transcriptView.hasOverride
                  ? t("transcript.override")
                  : t("transcript.followWith", {
                      view: t(`transcript.view.${transcriptView.globalView}`),
                    })
              }
            >
              <Eye size={12} className="shrink-0" />
              <select
                aria-label={t("transcript.label")}
                className="cursor-pointer bg-transparent text-[11px] text-ink-muted outline-none"
                value={transcriptView.hasOverride ? transcriptView.view : ""}
                onChange={(event) => {
                  const value = event.target.value;
                  if (value === "") transcriptView.followGlobal();
                  else transcriptView.setView(value as TranscriptView);
                }}
              >
                <option value="">{t("transcript.follow")}</option>
                {TRANSCRIPT_VIEWS.map((option) => (
                  <option key={option} value={option}>
                    {t(`transcript.view.${option}`)}
                  </option>
                ))}
              </select>
              <ChevronDown size={11} className="shrink-0 text-ink-subtle" />
            </label>
            <button
              type="button"
              className="flex items-center gap-1 rounded-md border border-line px-2 py-1 text-[11px] text-ink-muted hover:bg-[var(--cd-color-nav-bg)]"
              onClick={() => setUsageOpen(true)}
            >
              <Gauge size={12} />
              {t("chat.usage")}
            </button>
            <button
              type="button"
              className="flex items-center gap-1 rounded-md border border-line px-2 py-1 text-[11px] text-ink-muted hover:bg-[var(--cd-color-nav-bg)]"
              onClick={() => setToolLogsOpen(true)}
            >
              <Wrench size={12} />
              {t("chat.tools")}
            </button>
          </div>
        </header>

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
              onOpenTeams={() => openSetupDialog("teams")}
              onOpenConversation={() => openSetupDialog("conversation")}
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

        <div className="border-t border-line-subtle p-3">
          {error && (
            <div className="mb-2 flex items-start justify-between gap-2 rounded-lg border border-[var(--cd-color-danger-border)] bg-[var(--cd-color-danger-soft)] px-3 py-2 text-[12px] text-danger">
              <span>{error}</span>
              <button
                type="button"
                aria-label={t("chat.error.close")}
                onClick={() => setError("")}
              >
                <X size={13} />
              </button>
            </div>
          )}
          {needsLeadModel ? (
            <div className="rounded-lg border border-[var(--cd-color-warning-border)] bg-[var(--cd-color-warning-soft)] px-3 py-2 text-[12px] text-[var(--cd-color-warning)]">
              {t("chat.leadGuard")}
              <Link to="/settings" className="ml-1 underline">
                {t("chat.leadGuard.link")}
              </Link>
            </div>
          ) : (
            <div className="relative">
              {mentionQuery !== null && mentionMatches.length > 0 && (
                <div
                  role="listbox"
                  aria-label={t("chat.mention.title")}
                  className="absolute bottom-full left-0 mb-2 w-64 overflow-hidden rounded-lg border border-line bg-[var(--cd-chat-popover-bg)] shadow-[var(--cd-shadow-md)]"
                >
                  {mentionMatches.map((member) => (
                    <button
                      key={member.id}
                      type="button"
                      role="option"
                      aria-selected={false}
                      className="flex w-full items-center gap-2 px-3 py-2 text-left text-[12px] text-ink hover:bg-[var(--cd-color-nav-bg)]"
                      onClick={() => selectMention(member)}
                    >
                      <AgentAvatar
                        name={member.name}
                        avatarPath={member.avatarPath}
                        size={20}
                      />
                      <span className="truncate">{member.name}</span>
                      {member.role && (
                        <span className="ml-auto text-[11px] text-ink-subtle">
                          {member.role}
                        </span>
                      )}
                    </button>
                  ))}
                </div>
              )}

              {mentions.length > 0 && (
                <div className="mb-1.5 flex flex-wrap gap-1">
                  {mentions.map((member) => (
                    <span
                      key={member.id}
                      className="inline-flex items-center gap-1 rounded-full bg-[var(--cd-color-accent-soft)] px-2 py-0.5 text-[11px] text-accent-strong"
                    >
                      @{member.name}
                      <button
                        type="button"
                        aria-label={t("chat.mention.remove", { name: member.name })}
                        onClick={() => removeMention(member.id)}
                      >
                        <X size={11} />
                      </button>
                    </span>
                  ))}
                </div>
              )}

              <div className="flex items-end gap-2 rounded-lg border border-line bg-[var(--cd-chat-input-bg)] p-2">
                <button
                  type="button"
                  aria-label={t("chat.mention.button")}
                  title={t("chat.mention.button")}
                  disabled={members.length === 0}
                  className="grid size-8 shrink-0 place-items-center rounded-md text-ink-subtle hover:bg-[var(--cd-color-nav-bg)] disabled:opacity-30"
                  onClick={() => {
                    const next = `${draft}${draft && !draft.endsWith(" ") ? " " : ""}@`;
                    setDraft(next);
                    setMentionQuery("");
                    inputRef.current?.focus();
                  }}
                >
                  <AtSign size={15} />
                </button>
                <textarea
                  ref={inputRef}
                  className="max-h-40 min-h-9 flex-1 resize-none bg-transparent px-1 py-1.5 text-[13px] text-ink placeholder:text-ink-subtle"
                  placeholder={
                    members.length > 0
                      ? t("chat.placeholder.mentions")
                      : t("chat.placeholder.lead")
                  }
                  value={draft}
                  onChange={(event) => handleDraftChange(event.target.value)}
                  onKeyDown={(event) => {
                    if (event.key === "Escape") {
                      setMentionQuery(null);
                      return;
                    }
                    if (
                      (event.key === "Enter" || event.key === "Tab") &&
                      !event.shiftKey &&
                      mentionQuery !== null &&
                      mentionMatches.length > 0
                    ) {
                      event.preventDefault();
                      selectMention(mentionMatches[0]);
                      return;
                    }
                    if (event.key === "Enter" && !event.shiftKey) {
                      event.preventDefault();
                      void submit();
                    }
                  }}
                />
                <button
                  type="button"
                  aria-label={t("chat.send")}
                  disabled={!draft.trim() || sending}
                  className="grid size-8 place-items-center rounded-md bg-accent text-[var(--cd-color-text-on-accent)] disabled:opacity-40"
                  onClick={() => void submit()}
                >
                  <Send size={15} />
                </button>
              </div>
              <div className="mt-1 px-1 text-[11px] text-ink-subtle">
                {streamingIDs.size > 0
                  ? t("chat.hint.queue")
                  : mentions.length > 0
                    ? t("chat.hint.mentions", {
                        names: mentions.map((member) => member.name).join(", "),
                      })
                    : t("chat.hint.lead")}
              </div>
            </div>
          )}
        </div>
      </div>
      {teamMembers.length > 0 && (
        <aside
          data-testid="team-panel"
          aria-label={t("chat.teamPanel.title")}
          className={
            teamPanelCollapsed
              ? "flex h-full w-9 shrink-0 flex-col items-center border-l border-line-subtle py-2"
              : "flex h-full w-[260px] shrink-0 flex-col border-l border-line-subtle"
          }
        >
          {teamPanelCollapsed ? (
            <button
              type="button"
              aria-label={t("chat.teamPanel.expand")}
              title={t("chat.teamPanel.expand")}
              className="grid size-7 place-items-center rounded-md text-ink-muted hover:bg-[var(--cd-color-nav-bg)]"
              onClick={toggleTeamPanel}
            >
              <ChevronLeft size={15} />
            </button>
          ) : (
            <>
              <div className="flex items-center justify-between border-b border-line-subtle px-3 py-2">
                <span className="flex items-center gap-1.5 text-[12px] font-semibold text-ink">
                  <Users size={13} />
                  {t("chat.teamPanel.title")}
                </span>
                <button
                  type="button"
                  aria-label={t("chat.teamPanel.collapse")}
                  title={t("chat.teamPanel.collapse")}
                  className="grid size-6 place-items-center rounded-md text-ink-muted hover:bg-[var(--cd-color-nav-bg)]"
                  onClick={toggleTeamPanel}
                >
                  <ChevronRight size={15} />
                </button>
              </div>
              <div
                data-testid="team-panel-members"
                className="flex-1 overflow-y-auto px-2 py-2"
              >
                {teamMembers.map((member) => {
                  const status = member.enabled
                    ? (agentStatuses[member.id] ?? "idle")
                    : "disabled";
                  return (
                    <div
                      key={member.id}
                      className="flex items-center gap-2 rounded-lg px-2 py-1.5 hover:bg-[var(--cd-color-nav-bg)]"
                    >
                      <AgentAvatar
                        name={member.name}
                        avatarPath={member.avatarPath}
                        size={22}
                      />
                      <div className="min-w-0 flex-1">
                        <div className="truncate text-[12px] text-ink">
                          {member.name}
                        </div>
                        {member.role && (
                          <div className="truncate text-[10px] text-ink-subtle">
                            {member.role}
                          </div>
                        )}
                      </div>
                      <span className="inline-flex shrink-0 items-center gap-1 text-[10px] text-ink-subtle">
                        <span
                          className={`size-1.5 rounded-full ${
                            STATUS_DOT[status] ?? STATUS_DOT.idle
                          }`}
                        />
                        {t(`chat.teamPanel.status.${status}`)}
                      </span>
                    </div>
                  );
                })}
              </div>
              <div className="border-t border-line-subtle px-3 py-2">
                <div className="flex items-center gap-1 text-[10px] font-medium uppercase tracking-wide text-ink-subtle">
                  <FolderOpen size={11} />
                  {t("chat.teamPanel.workspace")}
                </div>
                <div
                  className={
                    workspacePath
                      ? "mt-1 truncate font-mono text-[11px] text-ink-muted"
                      : "mt-1 truncate text-[11px] text-ink-subtle"
                  }
                  title={workspacePath || t("chat.workspaceDefault")}
                >
                  {workspacePath || t("chat.workspaceDefault")}
                </div>
                <button
                  type="button"
                  className="mt-2 flex w-full items-center justify-center gap-1 rounded-md border border-line px-2 py-1 text-[11px] text-ink-muted hover:bg-[var(--cd-color-nav-bg)]"
                  onClick={() => openSetupDialog("teams")}
                >
                  <Users size={12} />
                  {t("chat.teamPanel.edit")}
                </button>
              </div>
            </>
          )}
        </aside>
      )}

      {pendingConfirmation && (
        <div
          role="dialog"
          aria-modal="true"
          aria-label={t("chat.confirm.title")}
          className="fixed inset-0 z-50 grid place-items-center bg-black/30 px-4"
        >
          <div className="w-full max-w-sm rounded-xl border border-line bg-surface p-4 shadow-[var(--cd-shadow-lg)]">
            <div className="flex items-center gap-2 text-[14px] font-semibold text-ink">
              <ShieldAlert size={16} />
              {t("chat.confirm.title")}
            </div>
            <p className="mt-2 text-[12px] text-ink-muted">
              {t("chat.confirm.body", {
                name: pendingConfirmation.agentName,
              })}
            </p>
            <div className="mt-4 flex justify-end gap-2">
              <button
                type="button"
                className="rounded-md border border-line px-3 py-1.5 text-[12px] text-ink-muted hover:bg-[var(--cd-color-nav-bg)]"
                onClick={() => void resolveConfirmation(false)}
              >
                {t("chat.confirm.deny")}
              </button>
              <button
                type="button"
                className="rounded-md bg-accent px-3 py-1.5 text-[12px] text-[var(--cd-color-text-on-accent)]"
                onClick={() => void resolveConfirmation(true)}
              >
                {t("chat.confirm.allow")}
              </button>
            </div>
          </div>
        </div>
      )}
      <UsageDialog
        open={usageOpen}
        conversationID={conversationID}
        agentName={agentName}
        refreshKey={usageRefresh}
        onClose={() => setUsageOpen(false)}
      />
      <ToolLogsDialog
        open={toolLogsOpen}
        conversationID={conversationID}
        agentName={agentName}
        onClose={() => setToolLogsOpen(false)}
      />
      <TeamsDialog
        open={setupDialog === "teams"}
        onClose={closeSetupDialog}
        onChanged={() => {
          refreshSidebar();
          setMembersVersion((version) => version + 1);
        }}
      />
      <NewConversationDialog
        open={setupDialog === "conversation"}
        onClose={closeSetupDialog}
        onNeedTeam={() => openSetupDialog("teams")}
        onCreated={(createdID) => {
          closeSetupDialog();
          refreshSidebar();
          navigate(`/chat/${createdID}`);
        }}
      />
    </div>
  );
}
