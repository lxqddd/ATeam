import { useCallback, useEffect, useState } from "react";
import { useLocation, useNavigate } from "react-router-dom";
import { Archive, ArchiveRestore, Plus, Trash2, Users } from "lucide-react";
import * as ConversationService from "../../../bindings/github.com/lxqddd/ATeam/internal/api/conversationservice";
import * as TeamService from "../../../bindings/github.com/lxqddd/ATeam/internal/api/teamservice";
import type { ConversationView } from "../../../bindings/github.com/lxqddd/ATeam/internal/api/models";
import type { Team } from "../../../bindings/github.com/lxqddd/ATeam/internal/store/models";
import { onMessageCreated } from "../../lib/events";
import { useUiStore } from "../../stores/ui";

function errorText(cause: unknown): string {
  return cause instanceof Error ? cause.message : String(cause);
}

function relativeTime(value: string): string {
  const time = Date.parse(value);
  if (Number.isNaN(time)) return "";
  const minutes = Math.max(0, Math.round((Date.now() - time) / 60000));
  if (minutes < 1) return "刚刚";
  if (minutes < 60) return `${minutes} 分钟前`;
  const hours = Math.round(minutes / 60);
  if (hours < 24) return `${hours} 小时前`;
  const days = Math.round(hours / 24);
  if (days < 7) return `${days} 天前`;
  return new Date(time).toLocaleDateString();
}

function TeamBadge({ name }: { name: string }) {
  return (
    <span className="grid size-6 shrink-0 place-items-center rounded-md bg-[var(--cd-color-accent-soft)] text-[10px] font-semibold text-accent-strong">
      {name.slice(0, 1).toUpperCase() || "T"}
    </span>
  );
}

export function ConversationsPanel() {
  const navigate = useNavigate();
  const pathname = useLocation().pathname;
  const sidebarVersion = useUiStore((s) => s.sidebarVersion);
  const openSetupDialog = useUiStore((s) => s.openSetupDialog);
  const refreshSidebar = useUiStore((s) => s.refreshSidebar);

  const [conversations, setConversations] = useState<ConversationView[]>([]);
  const [teams, setTeams] = useState<Record<string, Team>>({});
  const [showArchived, setShowArchived] = useState(false);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [busyID, setBusyID] = useState("");

  const load = useCallback(async () => {
    const [conversationRows, teamRows] = await Promise.all([
      ConversationService.ListConversations(showArchived),
      TeamService.ListTeams(),
    ]);
    setConversations(conversationRows ?? []);
    setTeams(
      Object.fromEntries((teamRows ?? []).map((team) => [team.id, team])),
    );
    setError("");
  }, [showArchived]);

  useEffect(() => {
    let cancelled = false;
    const timer = window.setTimeout(() => {
      if (cancelled) return;
      setLoading(true);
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
  }, [load, pathname, sidebarVersion]);

  useEffect(() => {
    let timer = 0;
    const off = onMessageCreated(() => {
      window.clearTimeout(timer);
      timer = window.setTimeout(() => {
        void load().catch(() => {});
      }, 150);
    });
    return () => {
      off();
      window.clearTimeout(timer);
    };
  }, [load]);

  async function toggleArchived(conversation: ConversationView) {
    setBusyID(conversation.id);
    setError("");
    try {
      await ConversationService.SetConversationArchived(
        conversation.id,
        !conversation.archived,
      );
      refreshSidebar();
      await load();
    } catch (cause) {
      setError(errorText(cause));
    } finally {
      setBusyID("");
    }
  }

  async function remove(conversation: ConversationView) {
    if (!window.confirm(`删除会话「${conversation.title || "新会话"}」？`)) {
      return;
    }
    setBusyID(conversation.id);
    setError("");
    try {
      await ConversationService.DeleteConversation(conversation.id);
      if (pathname === `/chat/${conversation.id}`) {
        navigate("/chat");
      }
      refreshSidebar();
      await load();
    } catch (cause) {
      setError(errorText(cause));
    } finally {
      setBusyID("");
    }
  }

  return (
    <div className="px-1 py-1">
      <div className="mb-2 flex items-center gap-1 px-1">
        <button
          type="button"
          className="flex flex-1 items-center justify-center gap-1 rounded-md border border-line px-2 py-1.5 text-[12px] text-ink-muted hover:bg-[var(--cd-color-nav-bg)]"
          onClick={() => openSetupDialog("conversation")}
        >
          <Plus size={13} />
          新建会话
        </button>
        <button
          type="button"
          aria-label="管理团队"
          title="管理团队"
          className="grid size-7 place-items-center rounded-md border border-line text-ink-muted hover:bg-[var(--cd-color-nav-bg)]"
          onClick={() => openSetupDialog("teams")}
        >
          <Users size={13} />
        </button>
      </div>

      {error && (
        <div className="mx-1 mb-2 rounded-md border border-[var(--cd-color-danger-border)] bg-[var(--cd-color-danger-soft)] px-2 py-1 text-[11px] text-danger">
          {error}
        </div>
      )}

      <div className="space-y-0.5">
        {loading && conversations.length === 0 && (
          <p className="px-2 py-3 text-center text-[11px] text-ink-subtle">
            加载中…
          </p>
        )}
        {!loading && conversations.length === 0 && (
          <div className="rounded-lg border border-dashed border-line px-3 py-4 text-center text-[12px] text-ink-subtle">
            还没有会话
          </div>
        )}
        {conversations.map((conversation) => {
          const active = pathname === `/chat/${conversation.id}`;
          const teamName = teams[conversation.teamId]?.name ?? "团队";
          return (
            <div
              key={conversation.id}
              className={[
                "group flex items-center gap-1 rounded-[10px] px-1",
                active ? "bg-[var(--cd-color-nav-bg)]" : "hover:bg-[var(--cd-color-nav-bg)]",
              ].join(" ")}
            >
              <button
                type="button"
                className="flex min-w-0 flex-1 items-center gap-2 py-1.5 text-left"
                onClick={() => navigate(`/chat/${conversation.id}`)}
              >
                <TeamBadge name={teamName} />
                <span className="min-w-0 flex-1">
                  <span className="block truncate text-[12px] text-ink">
                    {conversation.title || "新会话"}
                    {conversation.archived && (
                      <span className="ml-1 text-[10px] text-ink-subtle">
                        已归档
                      </span>
                    )}
                  </span>
                  <span className="block truncate text-[10px] text-ink-subtle">
                    {teamName} · {relativeTime(conversation.updatedAt)}
                  </span>
                </span>
                {conversation.unread > 0 && (
                  <span className="grid min-w-4 place-items-center rounded-full bg-accent px-1 text-[10px] leading-4 text-[var(--cd-color-text-on-accent)]">
                    {conversation.unread > 99 ? "99+" : conversation.unread}
                  </span>
                )}
              </button>
              <div className="flex opacity-0 transition-opacity group-hover:opacity-100">
                <button
                  type="button"
                  aria-label={conversation.archived ? "取消归档" : "归档会话"}
                  title={conversation.archived ? "取消归档" : "归档会话"}
                  disabled={busyID === conversation.id}
                  className="grid size-6 place-items-center rounded text-ink-subtle hover:text-ink"
                  onClick={() => void toggleArchived(conversation)}
                >
                  {conversation.archived ? (
                    <ArchiveRestore size={12} />
                  ) : (
                    <Archive size={12} />
                  )}
                </button>
                <button
                  type="button"
                  aria-label="删除会话"
                  title="删除会话"
                  disabled={busyID === conversation.id}
                  className="grid size-6 place-items-center rounded text-ink-subtle hover:text-danger"
                  onClick={() => void remove(conversation)}
                >
                  <Trash2 size={12} />
                </button>
              </div>
            </div>
          );
        })}
      </div>

      <button
        type="button"
        className="mt-2 w-full rounded-md px-2 py-1 text-left text-[11px] text-ink-subtle hover:bg-[var(--cd-color-nav-bg)]"
        onClick={() => setShowArchived((current) => !current)}
      >
        {showArchived ? "隐藏已归档" : "显示已归档"}
      </button>
    </div>
  );
}
