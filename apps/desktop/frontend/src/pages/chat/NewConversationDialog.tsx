import { useEffect, useState } from "react";
import { FolderOpen } from "lucide-react";
import * as ConversationService from "../../../bindings/github.com/lxqddd/ATeam/internal/api/conversationservice";
import * as TeamService from "../../../bindings/github.com/lxqddd/ATeam/internal/api/teamservice";
import type { Team } from "../../../bindings/github.com/lxqddd/ATeam/internal/store/models";
import { Modal } from "../../components/ui/Modal";
import { useI18n } from "../../lib/useI18n";

function errorText(cause: unknown): string {
  return cause instanceof Error ? cause.message : String(cause);
}

export function NewConversationDialog({
  open,
  onClose,
  onCreated,
  onNeedTeam,
}: {
  open: boolean;
  onClose: () => void;
  onCreated: (conversationID: string) => void;
  onNeedTeam: () => void;
}) {
  const { t } = useI18n();
  const [teams, setTeams] = useState<Team[]>([]);
  const [teamID, setTeamID] = useState("");
  const [workspace, setWorkspace] = useState("");
  const [loading, setLoading] = useState(false);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");

  useEffect(() => {
    if (!open) return;
    let cancelled = false;
    const timer = window.setTimeout(() => {
      if (cancelled) return;
      setLoading(true);
      TeamService.ListTeams()
        .then((rows) => {
          if (cancelled) return;
          const usable = (rows ?? []).filter(
            (team) => (team.memberIds ?? []).length > 0,
          );
          setTeams(usable);
          setTeamID((current) =>
            usable.some((team) => team.id === current)
              ? current
              : (usable[0]?.id ?? ""),
          );
        })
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
  }, [open]);

  if (!open) return null;

  async function pickWorkspace() {
    setError("");
    try {
      const picked = await ConversationService.PickWorkspace();
      if (picked) setWorkspace(picked);
    } catch (cause) {
      setError(errorText(cause));
    }
  }

  async function create() {
    if (!teamID) {
      setError(t("conversation.validation.team"));
      return;
    }
    setBusy(true);
    setError("");
    try {
      const conversation = await ConversationService.CreateConversation(
        teamID,
        workspace.trim(),
      );
      setWorkspace("");
      onCreated(conversation.id);
    } catch (cause) {
      setError(errorText(cause));
    } finally {
      setBusy(false);
    }
  }

  return (
    <Modal title={t("conversation.title")} onClose={onClose}>
      {error && (
        <div className="mb-3 rounded-md border border-[var(--cd-color-danger-border)] bg-[var(--cd-color-danger-soft)] px-3 py-2 text-[12px] text-danger">
          {error}
        </div>
      )}

      {loading && teams.length === 0 && (
        <p className="text-center text-[12px] text-ink-subtle">
          {t("common.loading")}
        </p>
      )}

      {!loading && teams.length === 0 && (
        <div className="space-y-3 text-center">
          <p className="rounded-lg border border-dashed border-line px-3 py-4 text-[12px] text-ink-subtle">
            {t("conversation.empty")}
          </p>
          <button
            type="button"
            className="rounded-md bg-accent px-3 py-1.5 text-[12px] text-[var(--cd-color-text-on-accent)]"
            onClick={onNeedTeam}
          >
            {t("conversation.needTeam")}
          </button>
        </div>
      )}

      {teams.length > 0 && (
        <div className="space-y-4">
          <div>
            <span className="mb-1 block text-[12px] text-ink-muted">
              {t("conversation.team")}
            </span>
            <div className="space-y-1">
              {teams.map((team) => (
                <label
                  key={team.id}
                  className="flex items-center gap-2 rounded-md border border-line px-3 py-2 text-[13px] hover:bg-[var(--cd-color-nav-bg)]"
                >
                  <input
                    type="radio"
                    name="conversation-team"
                    checked={teamID === team.id}
                    onChange={() => setTeamID(team.id)}
                  />
                  <span className="text-ink">{team.name}</span>
                  <span className="ml-auto text-[11px] text-ink-subtle">
                    {t("conversation.members", {
                      count: (team.memberIds ?? []).length,
                    })}
                  </span>
                </label>
              ))}
            </div>
          </div>

          <label className="block">
            <span className="mb-1 block text-[12px] text-ink-muted">
              {t("conversation.workspace")}
            </span>
            <div className="flex gap-2">
              <input
                className="min-w-0 flex-1 rounded-md border border-line bg-surface px-3 py-2 text-[13px] text-ink outline-none"
                value={workspace}
                onChange={(event) => setWorkspace(event.target.value)}
                placeholder={t("conversation.workspacePlaceholder")}
              />
              <button
                type="button"
                aria-label={t("conversation.pickWorkspace")}
                title={t("conversation.pickWorkspace")}
                className="grid size-9 shrink-0 place-items-center rounded-md border border-line text-ink-muted hover:bg-[var(--cd-color-nav-bg)]"
                onClick={() => void pickWorkspace()}
              >
                <FolderOpen size={14} />
              </button>
            </div>
          </label>

          <div className="flex justify-end gap-2">
            <button
              type="button"
              className="rounded-md border border-line px-3 py-1.5 text-[12px] text-ink-muted hover:bg-[var(--cd-color-nav-bg)]"
              onClick={onClose}
            >
              {t("common.cancel")}
            </button>
            <button
              type="button"
              disabled={busy}
              className="rounded-md bg-accent px-3 py-1.5 text-[12px] text-[var(--cd-color-text-on-accent)] disabled:opacity-40"
              onClick={() => void create()}
            >
              {t("conversation.create")}
            </button>
          </div>
        </div>
      )}
    </Modal>
  );
}
