import { ChevronLeft, ChevronRight, FolderOpen, Users } from "lucide-react";
import { useI18n } from "../../lib/useI18n";
import { useUiStore } from "../../stores/ui";
import { AgentAvatar } from "./AgentAvatar";
import type { TeamMember } from "./types";

const STATUS_DOT: Record<string, string> = {
  idle: "bg-[var(--cd-color-success)]",
  thinking: "bg-[var(--cd-color-warning)]",
  tool: "bg-[var(--cd-color-warning)]",
  error: "bg-[var(--cd-color-danger)]",
  disabled: "bg-[var(--cd-color-text-subtle)]",
};

export function TeamPanel({
  teamMembers,
  agentStatuses,
  workspacePath,
  onEdit,
}: {
  teamMembers: TeamMember[];
  agentStatuses: Record<string, string>;
  workspacePath: string | null;
  onEdit: () => void;
}) {
  const { t } = useI18n();
  const teamPanelCollapsed = useUiStore((s) => s.teamPanelCollapsed);
  const toggleTeamPanel = useUiStore((s) => s.toggleTeamPanel);

  return (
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
              onClick={onEdit}
            >
              <Users size={12} />
              {t("chat.teamPanel.edit")}
            </button>
          </div>
        </>
      )}
    </aside>
  );
}
