import { Modal } from "../../components/ui/Modal";
import { useI18n } from "../../lib/useI18n";
import type {
  Agent,
  Model,
  Provider,
} from "../../../bindings/github.com/lxqddd/ATeam/internal/store/models";
import type { AgentInput } from "../../../bindings/github.com/lxqddd/ATeam/internal/api/models";
import { useAgentDialog } from "./useAgentDialog";
import { AgentModelSection } from "./AgentModelSection";

const TOOL_LEVELS: { value: string; key: string }[] = [
  { value: "none", key: "agents.dialog.tools.none" },
  { value: "readonly", key: "agents.dialog.tools.readonly" },
  { value: "full", key: "agents.dialog.tools.full" },
];

export function AgentDialog({
  agent,
  providers,
  modelsByProvider,
  busy,
  onClose,
  onSave,
  onPickAvatar,
  onClearAvatar,
}: {
  agent?: Agent;
  providers: Provider[];
  modelsByProvider: Record<string, Model[]>;
  busy: boolean;
  onClose: () => void;
  onSave: (input: AgentInput) => Promise<void>;
  onPickAvatar?: () => Promise<Agent | null>;
  onClearAvatar?: () => Promise<Agent | null>;
}) {
  const { t } = useI18n();
  const {
    name,
    setName,
    role,
    setRole,
    description,
    setDescription,
    systemPrompt,
    setSystemPrompt,
    providerID,
    setProviderID,
    modelID,
    setModelID,
    thinking,
    setThinking,
    tools,
    setTools,
    enabled,
    setEnabled,
    avatarPath,
    error,
    editing,
    initial,
    selectedModels,
    submit,
    pickAvatar,
    clearAvatar,
  } = useAgentDialog({
    agent,
    providers,
    modelsByProvider,
    onSave,
    onClose,
    onPickAvatar,
    onClearAvatar,
  });

  return (
    <Modal title={editing ? t("agents.dialog.editTitle", { name: agent?.name ?? "" }) : t("agents.dialog.newTitle")} onClose={onClose}>
      <div className="space-y-4">
        <section>
          <h3 className="text-[12px] font-medium text-ink-muted">{t("agents.dialog.basic")}</h3>
          <div className="mt-2 flex items-center gap-3">
            {avatarPath ? (
              <img
                src={avatarPath}
                alt=""
                className="size-12 rounded-full object-cover"
              />
            ) : (
              <div className="grid size-12 place-items-center rounded-full bg-[var(--cd-color-accent-soft)] text-[16px] font-semibold text-accent-strong">
                {initial || "A"}
              </div>
            )}
            <div className="flex gap-2">
              <button
                type="button"
                disabled={busy || !editing}
                className="rounded-md border border-line px-2 py-1 text-[11px] text-ink-muted disabled:opacity-40"
                onClick={() => void pickAvatar()}
              >
                {t("agents.dialog.selectAvatar")}
              </button>
              {avatarPath && (
                <button
                  type="button"
                  disabled={busy}
                  className="rounded-md border border-line px-2 py-1 text-[11px] text-ink-muted"
                  onClick={() => void clearAvatar()}
                >
                  {t("agents.dialog.clear")}
                </button>
              )}
              {!editing && (
                <span className="self-center text-[11px] text-ink-subtle">
                  {t("agents.dialog.avatarHint")}
                </span>
              )}
            </div>
          </div>
          <p className="mt-1 text-[11px] text-ink-subtle">
            {t("agents.dialog.avatarSizeHint")}
          </p>

          <div className="mt-3 grid gap-3 sm:grid-cols-2">
            <label className="block text-[12px] text-ink-muted">
              {t("agents.dialog.name")}
              <input
                className="mt-1 w-full rounded-md border border-line bg-canvas px-2 py-1.5 text-[13px] text-ink"
                value={name}
                onChange={(event) => setName(event.target.value)}
                placeholder={t("agents.dialog.namePlaceholder")}
              />
            </label>
            <label className="block text-[12px] text-ink-muted">
              {t("agents.dialog.role")}
              <input
                className="mt-1 w-full rounded-md border border-line bg-canvas px-2 py-1.5 text-[13px] text-ink"
                value={role}
                onChange={(event) => setRole(event.target.value)}
                placeholder={t("agents.dialog.rolePlaceholder")}
              />
            </label>
          </div>
          <label className="mt-3 block text-[12px] text-ink-muted">
            {t("agents.dialog.description")}
            <input
              className="mt-1 w-full rounded-md border border-line bg-canvas px-2 py-1.5 text-[13px] text-ink"
              value={description}
              onChange={(event) => setDescription(event.target.value)}
              placeholder={t("agents.dialog.descriptionPlaceholder")}
            />
          </label>
        </section>

        <section>
          <h3 className="text-[12px] font-medium text-ink-muted">{t("agents.dialog.persona")}</h3>
          <textarea
            className="mt-2 min-h-28 w-full resize-y rounded-md border border-line bg-canvas px-2 py-1.5 text-[13px] text-ink"
            value={systemPrompt}
            onChange={(event) => setSystemPrompt(event.target.value)}
            placeholder={t("agents.dialog.personaPlaceholder")}
          />
        </section>

        <AgentModelSection
          providers={providers}
          providerID={providerID}
          setProviderID={setProviderID}
          modelID={modelID}
          setModelID={setModelID}
          selectedModels={selectedModels}
          thinking={thinking}
          setThinking={setThinking}
        />

        <section>
          <h3 className="text-[12px] font-medium text-ink-muted">{t("agents.dialog.tools")}</h3>
          <div className="mt-2 inline-flex rounded-lg border border-line p-0.5">
            {TOOL_LEVELS.map((level) => (
              <button
                key={level.value}
                type="button"
                className={[
                  "rounded-md px-3 py-1 text-[12px]",
                  tools === level.value
                    ? "bg-[var(--cd-color-nav-bg)] text-ink"
                    : "text-ink-muted",
                ].join(" ")}
                onClick={() => setTools(level.value)}
              >
                {t(level.key)}
              </button>
            ))}
          </div>
          {tools === "full" && (
            <p className="mt-2 text-[12px] text-[var(--cd-color-warning)]">
              {t("agents.dialog.fullWarning")}
            </p>
          )}
        </section>

        <label className="flex items-center gap-2 text-[12px] text-ink-muted">
          <input
            type="checkbox"
            checked={enabled}
            onChange={(event) => setEnabled(event.target.checked)}
          />
          {t("agents.dialog.enable")}
        </label>

        {error && <p className="text-[12px] text-danger">{error}</p>}

        <div className="flex justify-end gap-2 pt-1">
          <button
            type="button"
            className="rounded-md border border-line px-3 py-1.5 text-[12px] text-ink-muted"
            onClick={onClose}
          >
            {t("common.cancel")}
          </button>
          <button
            type="button"
            disabled={busy || !name.trim()}
            className="rounded-md bg-accent px-3 py-1.5 text-[12px] text-[var(--cd-color-text-on-accent)] disabled:opacity-40"
            onClick={() => void submit()}
          >
            {t("common.save")}
          </button>
        </div>
      </div>
    </Modal>
  );
}
