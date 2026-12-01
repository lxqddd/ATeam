import { useEffect, useMemo, useState } from "react";
import { Plus, Trash2, Users } from "lucide-react";
import * as AgentService from "../../../bindings/github.com/lxqddd/ATeam/internal/api/agentservice";
import * as TeamService from "../../../bindings/github.com/lxqddd/ATeam/internal/api/teamservice";
import type { TeamDeletionImpact } from "../../../bindings/github.com/lxqddd/ATeam/internal/api/models";
import type { Agent, Team } from "../../../bindings/github.com/lxqddd/ATeam/internal/store/models";
import { Modal } from "../../components/ui/Modal";
import { useI18n } from "../../lib/useI18n";

function errorText(cause: unknown): string {
  return cause instanceof Error ? cause.message : String(cause);
}

type TeamForm = {
  id?: string;
  name: string;
  memberIDs: string[];
};

export function TeamsDialog({
  open,
  onClose,
  onChanged,
}: {
  open: boolean;
  onClose: () => void;
  onChanged: () => void;
}) {
  const { t } = useI18n();
  const [teams, setTeams] = useState<Team[]>([]);
  const [agents, setAgents] = useState<Agent[]>([]);
  const [form, setForm] = useState<TeamForm | null>(null);
  const [deleting, setDeleting] = useState<{
    team: Team;
    impact: TeamDeletionImpact;
  } | null>(null);
  const [loading, setLoading] = useState(false);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");

  useEffect(() => {
    if (!open) return;
    let cancelled = false;
    const timer = window.setTimeout(() => {
      if (cancelled) return;
      setLoading(true);
      Promise.all([TeamService.ListTeams(), AgentService.ListAgents()])
        .then(([teamRows, agentRows]) => {
          if (cancelled) return;
          setTeams(teamRows ?? []);
          setAgents((agentRows ?? []).filter((agent) => agent.enabled));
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

  const agentByID = useMemo(
    () => new Map(agents.map((agent) => [agent.id, agent])),
    [agents],
  );

  if (!open) return null;

  async function reload() {
    const [teamRows, agentRows] = await Promise.all([
      TeamService.ListTeams(),
      AgentService.ListAgents(),
    ]);
    setTeams(teamRows ?? []);
    setAgents((agentRows ?? []).filter((agent) => agent.enabled));
  }

  async function save() {
    if (!form) return;
    const name = form.name.trim();
    if (!name) {
      setError(t("teams.validation.name"));
      return;
    }
    if (form.memberIDs.length === 0) {
      setError(t("teams.validation.members"));
      return;
    }
    setBusy(true);
    setError("");
    try {
      if (form.id) {
        await TeamService.UpdateTeam(form.id, {
          name,
          memberIds: form.memberIDs,
        });
      } else {
        await TeamService.CreateTeam({ name, memberIds: form.memberIDs });
      }
      setForm(null);
      onChanged();
      await reload();
    } catch (cause) {
      setError(errorText(cause));
    } finally {
      setBusy(false);
    }
  }

  async function remove(team: Team) {
    setError("");
    setBusy(true);
    try {
      const impact = await TeamService.GetTeamDeletionImpact(team.id);
      setDeleting({
        team,
        impact: impact ?? { conversationCount: 0, conversations: [] },
      });
    } catch (cause) {
      setError(errorText(cause));
    } finally {
      setBusy(false);
    }
  }

  async function confirmRemove() {
    if (!deleting) return;
    const { team, impact } = deleting;
    setBusy(true);
    setError("");
    try {
      await TeamService.DeleteTeam(team.id, impact.conversationCount > 0);
      setDeleting(null);
      onChanged();
      await reload();
    } catch (cause) {
      setError(errorText(cause));
    } finally {
      setBusy(false);
    }
  }

  function toggleMember(id: string) {
    if (!form) return;
    setForm((current) => {
      if (!current) return current;
      if (current.memberIDs.includes(id)) {
        return {
          ...current,
          memberIDs: current.memberIDs.filter((memberID) => memberID !== id),
        };
      }
      if (current.memberIDs.length >= 8) return current;
      return { ...current, memberIDs: [...current.memberIDs, id] };
    });
  }

  return (
    <Modal title={
        deleting
          ? t("teams.deleteConfirm", { name: deleting.team.name })
          : form
            ? form.id
              ? t("teams.edit")
              : t("teams.new")
            : t("teams.title")
      } onClose={deleting ? () => setDeleting(null) : onClose}>
      {error && (
        <div className="mb-3 rounded-md border border-[var(--cd-color-danger-border)] bg-[var(--cd-color-danger-soft)] px-3 py-2 text-[12px] text-danger">
          {error}
        </div>
      )}

      {deleting && (
        <div className="space-y-3">
          <p className="text-[12px] text-ink-muted">
            {deleting.impact.conversationCount > 0
              ? t("teams.deleteImpact", {
                  count: deleting.impact.conversationCount,
                })
              : t("teams.deleteImpactNone")}
          </p>
          {deleting.impact.conversationCount > 0 && (
            <ul className="max-h-48 space-y-1 overflow-y-auto rounded-lg border border-line p-2">
              {(deleting.impact.conversations ?? []).map((conversation) => (
                <li
                  key={conversation.id}
                  className="truncate text-[12px] text-ink"
                >
                  {conversation.title || t("panel.untitled")}
                </li>
              ))}
            </ul>
          )}
          <div className="flex justify-end gap-2">
            <button
              type="button"
              className="rounded-md border border-line px-3 py-1.5 text-[12px] text-ink-muted hover:bg-[var(--cd-color-nav-bg)]"
              onClick={() => setDeleting(null)}
            >
              {t("common.cancel")}
            </button>
            <button
              type="button"
              disabled={busy}
              className="rounded-md border border-[var(--cd-color-danger-border)] px-3 py-1.5 text-[12px] text-danger hover:bg-[var(--cd-color-danger-soft)] disabled:opacity-40"
              onClick={() => void confirmRemove()}
            >
              {t("teams.deleteConfirmAction")}
            </button>
          </div>
        </div>
      )}

      {!form && !deleting && (
        <div className="space-y-2">
          {loading && teams.length === 0 && (
            <p className="text-center text-[12px] text-ink-subtle">
              {t("common.loading")}
            </p>
          )}
          {!loading && teams.length === 0 && (
            <p className="rounded-lg border border-dashed border-line px-3 py-4 text-center text-[12px] text-ink-subtle">
              {t("teams.empty")}
            </p>
          )}
          {teams.map((team) => (
            <div
              key={team.id}
              className="flex items-center gap-2 rounded-lg border border-line px-3 py-2"
            >
              <Users size={14} className="text-ink-subtle" />
              <div className="min-w-0 flex-1">
                <div className="truncate text-[13px] text-ink">{team.name}</div>
                <div className="text-[11px] text-ink-subtle">
                  {(team.memberIds ?? [])
                    .map((id) => agentByID.get(id)?.name ?? t("teams.disabledMember"))
                    .join("、")}
                </div>
              </div>
              <button
                type="button"
                className="rounded border border-line px-2 py-1 text-[11px] text-ink-muted hover:bg-[var(--cd-color-nav-bg)]"
                onClick={() =>
                  setForm({
                    id: team.id,
                    name: team.name,
                    memberIDs: [...(team.memberIds ?? [])],
                  })
                }
              >
                {t("teams.editButton")}
              </button>
              <button
                type="button"
                aria-label={t("teams.delete", { name: team.name })}
                className="grid size-7 place-items-center rounded border border-line text-ink-subtle hover:text-danger"
                onClick={() => void remove(team)}
              >
                <Trash2 size={12} />
              </button>
            </div>
          ))}
          <button
            type="button"
            disabled={agents.length === 0}
            className="flex w-full items-center justify-center gap-1 rounded-md border border-line px-3 py-2 text-[12px] text-ink-muted hover:bg-[var(--cd-color-nav-bg)] disabled:opacity-40"
            onClick={() => setForm({ name: "", memberIDs: [] })}
          >
            <Plus size={13} />
            {t("teams.new")}
          </button>
          {agents.length === 0 && (
            <p className="text-center text-[11px] text-ink-subtle">
              {t("teams.noAgents")}
            </p>
          )}
        </div>
      )}

      {form && (
        <div className="space-y-4">
          <label className="block">
            <span className="mb-1 block text-[12px] text-ink-muted">
              {t("teams.name")}
            </span>
            <input
              className="w-full rounded-md border border-line bg-surface px-3 py-2 text-[13px] text-ink"
              value={form.name}
              onChange={(event) =>
                setForm({ ...form, name: event.target.value })
              }
              placeholder={t("teams.namePlaceholder")}
            />
          </label>
          <div>
            <div className="mb-1 flex items-center justify-between text-[12px] text-ink-muted">
              <span>{t("teams.members")}</span>
              <span className="text-[11px] text-ink-subtle">
                {form.memberIDs.length}/8
              </span>
            </div>
            <div className="max-h-64 space-y-1 overflow-y-auto rounded-lg border border-line p-1">
              {agents.map((agent) => {
                const selected = form.memberIDs.includes(agent.id);
                const disabled = !selected && form.memberIDs.length >= 8;
                return (
                  <label
                    key={agent.id}
                    className={[
                      "flex items-center gap-2 rounded-md px-2 py-1.5 text-[12px]",
                      disabled ? "opacity-40" : "hover:bg-[var(--cd-color-nav-bg)]",
                    ].join(" ")}
                  >
                    <input
                      type="checkbox"
                      checked={selected}
                      disabled={disabled}
                      onChange={() => toggleMember(agent.id)}
                    />
                    <span className="text-ink">{agent.name}</span>
                    {agent.role && (
                      <span className="text-[11px] text-ink-subtle">
                        {agent.role}
                      </span>
                    )}
                  </label>
                );
              })}
            </div>
          </div>
          <div className="flex justify-end gap-2">
            <button
              type="button"
              className="rounded-md border border-line px-3 py-1.5 text-[12px] text-ink-muted hover:bg-[var(--cd-color-nav-bg)]"
              onClick={() => setForm(null)}
            >
              {t("common.cancel")}
            </button>
            <button
              type="button"
              disabled={busy}
              className="rounded-md bg-accent px-3 py-1.5 text-[12px] text-[var(--cd-color-text-on-accent)] disabled:opacity-40"
              onClick={() => void save()}
            >
              {t("common.save")}
            </button>
          </div>
        </div>
      )}
    </Modal>
  );
}
