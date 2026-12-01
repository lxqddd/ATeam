import { useCallback, useEffect, useState } from "react";
import { useLocation, useNavigate } from "react-router-dom";
import { Archive, ArchiveRestore, Pencil, Plus, Trash2, Users } from "lucide-react";
import * as ConversationService from "../../../bindings/github.com/lxqddd/ATeam/internal/api/conversationservice";
import * as TeamService from "../../../bindings/github.com/lxqddd/ATeam/internal/api/teamservice";
import type { ConversationView } from "../../../bindings/github.com/lxqddd/ATeam/internal/api/models";
import type { Team } from "../../../bindings/github.com/lxqddd/ATeam/internal/store/models";
import { Modal } from "../../components/ui/Modal";
import { onMessageCreated } from "../../lib/events";
import { formatRelativeTime } from "../../lib/format";
import { useI18n } from "../../lib/useI18n";
import { useUiStore } from "../../stores/ui";

function errorText(cause: unknown): string {
  return cause instanceof Error ? cause.message : String(cause);
}

function TeamBadge({ name }: { name: string }) {
  return (
    <span className="grid size-6 shrink-0 place-items-center rounded-md bg-[var(--cd-color-accent-soft)] text-[10px] font-semibold text-accent-strong">
      {name.slice(0, 1).toUpperCase() || "T"}
    </span>
  );
}

export function ConversationsPanel() {
  const { t, locale } = useI18n();
  const navigate = useNavigate();
  const pathname = useLocation().pathname;
  const sidebarVersion = useUiStore((s) => s.sidebarVersion);
  const openSetupDialog = useUiStore((s) => s.openSetupDialog);
  const refreshSidebar = useUiStore((s) => s.refreshSidebar);
  const recordConversationRename = useUiStore(
    (s) => s.recordConversationRename,
  );

  const [conversations, setConversations] = useState<ConversationView[]>([]);
  const [teams, setTeams] = useState<Record<string, Team>>({});
  const [showArchived, setShowArchived] = useState(false);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [busyID, setBusyID] = useState("");
  const [renaming, setRenaming] = useState<{ id: string; title: string } | null>(
    null,
  );
  const [renameError, setRenameError] = useState("");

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
    if (
      !window.confirm(
        t("panel.deleteConfirm", {
          title: conversation.title || t("panel.untitled"),
        }),
      )
    ) {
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

  async function submitRename() {
    if (!renaming) return;
    const title = renaming.title.trim();
    if (!title) {
      setRenameError(t("panel.renameEmpty"));
      return;
    }
    const { id } = renaming;
    setBusyID(id);
    setRenameError("");
    try {
      await ConversationService.RenameConversation(id, title);
      setConversations((previous) =>
        previous.map((conversation) =>
          conversation.id === id ? { ...conversation, title } : conversation,
        ),
      );
      recordConversationRename(id, title);
      setRenaming(null);
    } catch (cause) {
      setRenameError(errorText(cause));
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
          {t("panel.newConversation")}
        </button>
        <button
          type="button"
          aria-label={t("panel.manageTeams")}
          title={t("panel.manageTeams")}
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
            {t("common.loading")}
          </p>
        )}
        {!loading && conversations.length === 0 && (
          <div className="rounded-lg border border-dashed border-line px-3 py-4 text-center text-[12px] text-ink-subtle">
            {t("panel.empty")}
          </div>
        )}
        {conversations.map((conversation) => {
          const active = pathname === `/chat/${conversation.id}`;
          const teamName = teams[conversation.teamId]?.name ?? t("panel.teamFallback");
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
                    {conversation.title || t("panel.untitled")}
                    {conversation.archived && (
                      <span className="ml-1 text-[10px] text-ink-subtle">
                        {t("panel.archived")}
                      </span>
                    )}
                  </span>
                  <span className="block truncate text-[10px] text-ink-subtle">
                    {teamName} ·{" "}
                    {formatRelativeTime(conversation.updatedAt, locale, t)}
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
                  aria-label={t("panel.rename")}
                  title={t("panel.rename")}
                  disabled={busyID === conversation.id}
                  className="grid size-6 place-items-center rounded text-ink-subtle hover:text-ink"
                  onClick={() => {
                    setRenaming({
                      id: conversation.id,
                      title: conversation.title ?? "",
                    });
                    setRenameError("");
                  }}
                >
                  <Pencil size={12} />
                </button>
                <button
                  type="button"
                  aria-label={
                    conversation.archived
                      ? t("panel.unarchive")
                      : t("panel.archive")
                  }
                  title={
                    conversation.archived
                      ? t("panel.unarchive")
                      : t("panel.archive")
                  }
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
                  aria-label={t("panel.delete")}
                  title={t("panel.delete")}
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
        {showArchived ? t("panel.hideArchived") : t("panel.showArchived")}
      </button>

      {renaming && (
        <Modal title={t("panel.rename")} onClose={() => setRenaming(null)}>
          <form
            className="space-y-3"
            onSubmit={(event) => {
              event.preventDefault();
              void submitRename();
            }}
          >
            <input
              autoFocus
              aria-label={t("panel.renameLabel")}
              maxLength={100}
              value={renaming.title}
              onChange={(event) =>
                setRenaming((current) =>
                  current ? { ...current, title: event.target.value } : current,
                )
              }
              className="w-full rounded-md border border-line bg-[var(--cd-chat-input-bg)] px-2 py-1.5 text-[13px] text-ink outline-none focus:border-accent"
            />
            {renameError && (
              <p className="text-[11px] text-danger">{renameError}</p>
            )}
            <div className="flex justify-end gap-2">
              <button
                type="button"
                className="rounded-md border border-line px-3 py-1.5 text-[12px] text-ink-muted hover:bg-[var(--cd-color-nav-bg)]"
                onClick={() => setRenaming(null)}
              >
                {t("common.cancel")}
              </button>
              <button
                type="submit"
                disabled={busyID === renaming.id}
                className="rounded-md bg-accent px-3 py-1.5 text-[12px] text-[var(--cd-color-text-on-accent)] disabled:opacity-40"
              >
                {t("panel.renameSave")}
              </button>
            </div>
          </form>
        </Modal>
      )}
    </div>
  );
}
