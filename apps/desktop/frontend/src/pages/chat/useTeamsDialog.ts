import { useEffect, useMemo, useState } from "react";
import * as AgentService from "../../../bindings/github.com/lxqddd/ATeam/internal/api/agentservice";
import * as TeamService from "../../../bindings/github.com/lxqddd/ATeam/internal/api/teamservice";
import type { TeamDeletionImpact } from "../../../bindings/github.com/lxqddd/ATeam/internal/api/models";
import type { Agent, Team } from "../../../bindings/github.com/lxqddd/ATeam/internal/store/models";
import { useI18n } from "../../lib/useI18n";

function errorText(cause: unknown): string {
  return cause instanceof Error ? cause.message : String(cause);
}

type TeamForm = {
  id?: string;
  name: string;
  memberIDs: string[];
};

export function useTeamsDialog({
  open,
  onChanged,
}: {
  open: boolean;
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

  return {
    teams,
    agents,
    agentByID,
    form,
    deleting,
    loading,
    busy,
    error,
    setForm,
    setDeleting,
    save,
    remove,
    confirmRemove,
    toggleMember,
  };
}
