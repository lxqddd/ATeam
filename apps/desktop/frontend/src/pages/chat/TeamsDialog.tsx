import { useEffect, useMemo, useState } from "react";
import { Plus, Trash2, Users } from "lucide-react";
import * as AgentService from "../../../bindings/github.com/lxqddd/ATeam/internal/api/agentservice";
import * as TeamService from "../../../bindings/github.com/lxqddd/ATeam/internal/api/teamservice";
import type { Agent, Team } from "../../../bindings/github.com/lxqddd/ATeam/internal/store/models";
import { Modal } from "../../components/ui/Modal";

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
  const [teams, setTeams] = useState<Team[]>([]);
  const [agents, setAgents] = useState<Agent[]>([]);
  const [form, setForm] = useState<TeamForm | null>(null);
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
      setError("请填写团队名称");
      return;
    }
    if (form.memberIDs.length === 0) {
      setError("至少选择 1 名成员");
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
    if (!window.confirm(`删除团队「${team.name}」？`)) return;
    setBusy(true);
    setError("");
    try {
      await TeamService.DeleteTeam(team.id);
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
    <Modal title={form ? (form.id ? "编辑团队" : "新建团队") : "团队"} onClose={onClose}>
      {error && (
        <div className="mb-3 rounded-md border border-[var(--cd-color-danger-border)] bg-[var(--cd-color-danger-soft)] px-3 py-2 text-[12px] text-danger">
          {error}
        </div>
      )}

      {!form && (
        <div className="space-y-2">
          {loading && teams.length === 0 && (
            <p className="text-center text-[12px] text-ink-subtle">加载中…</p>
          )}
          {!loading && teams.length === 0 && (
            <p className="rounded-lg border border-dashed border-line px-3 py-4 text-center text-[12px] text-ink-subtle">
              还没有团队。团队至少需要 1 名启用的 Agent。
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
                    .map((id) => agentByID.get(id)?.name ?? "已停用成员")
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
                编辑
              </button>
              <button
                type="button"
                aria-label={`删除团队 ${team.name}`}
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
            新建团队
          </button>
          {agents.length === 0 && (
            <p className="text-center text-[11px] text-ink-subtle">
              先在 Agents 页面创建并启用至少一个 Agent。
            </p>
          )}
        </div>
      )}

      {form && (
        <div className="space-y-4">
          <label className="block">
            <span className="mb-1 block text-[12px] text-ink-muted">团队名称</span>
            <input
              className="w-full rounded-md border border-line bg-surface px-3 py-2 text-[13px] text-ink outline-none"
              value={form.name}
              onChange={(event) =>
                setForm({ ...form, name: event.target.value })
              }
              placeholder="例如：登录项目组"
            />
          </label>
          <div>
            <div className="mb-1 flex items-center justify-between text-[12px] text-ink-muted">
              <span>成员（1–8 名）</span>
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
              取消
            </button>
            <button
              type="button"
              disabled={busy}
              className="rounded-md bg-accent px-3 py-1.5 text-[12px] text-[var(--cd-color-text-on-accent)] disabled:opacity-40"
              onClick={() => void save()}
            >
              保存
            </button>
          </div>
        </div>
      )}
    </Modal>
  );
}
