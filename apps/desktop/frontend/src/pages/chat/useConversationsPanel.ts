import { useCallback, useEffect, useState } from "react";
import { useLocation, useNavigate } from "react-router-dom";
import * as ConversationService from "../../../bindings/github.com/lxqddd/ATeam/internal/api/conversationservice";
import * as TeamService from "../../../bindings/github.com/lxqddd/ATeam/internal/api/teamservice";
import type { ConversationView } from "../../../bindings/github.com/lxqddd/ATeam/internal/api/models";
import type { Team } from "../../../bindings/github.com/lxqddd/ATeam/internal/store/models";
import { onMessageCreated, onUnread } from "../../lib/events";
import { useI18n } from "../../lib/useI18n";
import { useUiStore } from "../../stores/ui";

function errorText(cause: unknown): string {
  return cause instanceof Error ? cause.message : String(cause);
}

export function useConversationsPanel() {
  const { t } = useI18n();
  const navigate = useNavigate();
  const pathname = useLocation().pathname;
  const sidebarVersion = useUiStore((s) => s.sidebarVersion);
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

  // Badges update immediately from unread events; the debounced list reload
  // above stays as the fallback for ordering and full refreshes. The open
  // conversation is skipped because visiting it already marks it read.
  useEffect(() => {
    const activeID = pathname.startsWith("/chat/")
      ? pathname.slice("/chat/".length)
      : "";
    const off = onUnread((event) => {
      if (event.conversationId === activeID) return;
      setConversations((previous) =>
        previous.map((conversation) =>
          conversation.id === event.conversationId
            ? { ...conversation, unread: event.count }
            : conversation,
        ),
      );
    });
    return off;
  }, [pathname]);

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

  return {
    conversations,
    teams,
    showArchived,
    setShowArchived,
    loading,
    error,
    busyID,
    renaming,
    setRenaming,
    renameError,
    setRenameError,
    toggleArchived,
    remove,
    submitRename,
  };
}
