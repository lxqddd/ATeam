import {
  Copy,
  ImagePlus,
  Pencil,
  Trash2,
  UserRound,
  X,
} from "lucide-react";
import type { Agent } from "../../../bindings/github.com/lxqddd/ATeam/internal/store/models";
import type { Model } from "../../../bindings/github.com/lxqddd/ATeam/internal/store/models";
import { useI18n } from "../../lib/useI18n";

const TOOL_LABELS: Record<string, string> = {
  none: "agents.tools.none",
  readonly: "agents.tools.readonly",
  full: "agents.tools.full",
};

function IconButton({
  label,
  icon: Icon,
  onClick,
  disabled,
  danger,
}: {
  label: string;
  icon: typeof Pencil;
  onClick: () => void;
  disabled?: boolean;
  danger?: boolean;
}) {
  return (
    <button
      type="button"
      aria-label={label}
      title={label}
      disabled={disabled}
      onClick={onClick}
      className={[
        "grid size-7 place-items-center rounded-md border border-line text-ink-muted hover:bg-[var(--cd-color-nav-bg)] disabled:opacity-40",
        danger ? "hover:text-danger" : "",
      ].join(" ")}
    >
      <Icon size={14} />
    </button>
  );
}

export function AgentCard({
  agent,
  model,
  busy,
  onEdit,
  onDuplicate,
  onDelete,
  onToggle,
  onPickAvatar,
  onClearAvatar,
}: {
  agent: Agent;
  model?: Model;
  busy: boolean;
  onEdit: () => void;
  onDuplicate: () => void;
  onDelete: () => void;
  onToggle: () => void;
  onPickAvatar: () => void;
  onClearAvatar: () => void;
}) {
  const { t } = useI18n();
  const initial = agent.name.slice(0, 1).toUpperCase();

  return (
    <article className="rounded-xl border border-line bg-surface p-4">
      <div className="flex items-start gap-3">
        {agent.avatarPath ? (
          <img
            src={agent.avatarPath}
            alt=""
            className="size-10 shrink-0 rounded-full object-cover"
          />
        ) : (
          <div className="grid size-10 shrink-0 place-items-center rounded-full bg-[var(--cd-color-accent-soft)] text-[15px] font-semibold text-accent-strong">
            {initial || <UserRound size={18} />}
          </div>
        )}
        <div className="min-w-0 flex-1">
          <div className="flex flex-wrap items-center gap-2">
            <h2 className="truncate text-[15px] font-semibold text-ink">
              {agent.name}
            </h2>
            {agent.role && (
              <span className="rounded-full bg-[var(--cd-color-neutral-soft)] px-2 py-0.5 text-[11px] text-ink-muted">
                {agent.role}
              </span>
            )}
            {!agent.enabled && (
              <span className="rounded-full bg-[var(--cd-color-warning-soft)] px-2 py-0.5 text-[11px] text-[var(--cd-color-warning)]">
                {t("common.disabled")}
              </span>
            )}
          </div>
          <p className="mt-1 line-clamp-2 text-[12px] text-ink-muted">
            {agent.description || t("agents.noDescription")}
          </p>
          <div className="mt-2 flex flex-wrap gap-2 text-[11px] text-ink-subtle">
            <span>{model ? model.displayName || model.modelKey : t("agents.noModel")}</span>
            <span>·</span>
            <span>
              {TOOL_LABELS[agent.toolsLevel]
                ? t(TOOL_LABELS[agent.toolsLevel])
                : agent.toolsLevel}
            </span>
            <span>·</span>
            <span>{t("agents.thinking", { level: agent.thinkingLevel })}</span>
          </div>
        </div>
      </div>

      <div className="mt-3 flex flex-wrap items-center justify-end gap-1">
        <IconButton label={t("agents.setAvatar")} icon={ImagePlus} onClick={onPickAvatar} disabled={busy} />
        {agent.avatarPath && (
          <IconButton label={t("agents.clearAvatar")} icon={X} onClick={onClearAvatar} disabled={busy} />
        )}
        <IconButton label={t("agents.edit")} icon={Pencil} onClick={onEdit} disabled={busy} />
        <IconButton label={t("agents.duplicate")} icon={Copy} onClick={onDuplicate} disabled={busy} />
        <IconButton
          label={t("agents.delete")}
          icon={Trash2}
          onClick={onDelete}
          disabled={busy}
          danger
        />
        <button
          type="button"
          className="rounded-md border border-line px-2 py-1 text-[11px] text-ink-muted hover:bg-[var(--cd-color-nav-bg)]"
          onClick={onToggle}
          disabled={busy}
        >
          {agent.enabled ? t("common.disable") : t("common.enable")}
        </button>
      </div>
    </article>
  );
}
