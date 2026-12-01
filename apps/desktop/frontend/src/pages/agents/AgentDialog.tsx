import { useState } from "react";
import { Link } from "react-router-dom";
import { Modal } from "../../components/ui/Modal";
import { useI18n } from "../../lib/useI18n";
import type {
  Agent,
  Model,
  Provider,
} from "../../../bindings/github.com/lxqddd/ATeam/internal/store/models";
import type { AgentInput } from "../../../bindings/github.com/lxqddd/ATeam/internal/api/models";

const THINKING_LEVELS = [
  "off",
  "minimal",
  "low",
  "medium",
  "high",
  "xhigh",
  "max",
];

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
  const editing = Boolean(agent);
  const initialProvider = agent
    ? providers.find((provider) =>
        (modelsByProvider[provider.id] ?? []).some(
          (model) => model.id === agent.modelId,
        ),
      )?.id ?? ""
    : "";
  const [name, setName] = useState(agent?.name ?? "");
  const [role, setRole] = useState(agent?.role ?? "");
  const [description, setDescription] = useState(agent?.description ?? "");
  const [systemPrompt, setSystemPrompt] = useState(agent?.systemPrompt ?? "");
  const [providerID, setProviderID] = useState(initialProvider);
  const [modelID, setModelID] = useState(agent?.modelId ?? "");
  const [thinking, setThinking] = useState(agent?.thinkingLevel ?? "off");
  const [tools, setTools] = useState(agent?.toolsLevel ?? "none");
  const [enabled, setEnabled] = useState(agent?.enabled ?? true);
  const [avatarPath, setAvatarPath] = useState(agent?.avatarPath ?? "");
  const [error, setError] = useState("");

  const selectedModels = (modelsByProvider[providerID] ?? []).filter(
    (model) => model.enabled,
  );
  const initial = name.trim().slice(0, 1).toUpperCase();

  async function submit() {
    setError("");
    try {
      await onSave({
        name: name.trim(),
        avatarPath,
        role: role.trim(),
        description: description.trim(),
        systemPrompt,
        modelId: modelID,
        thinkingLevel: thinking,
        toolsLevel: tools,
        enabled,
      });
      onClose();
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : String(cause));
    }
  }

  async function pickAvatar() {
    if (!onPickAvatar) return;
    setError("");
    try {
      const updated = await onPickAvatar();
      if (updated) setAvatarPath(updated.avatarPath);
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : String(cause));
    }
  }

  async function clearAvatar() {
    if (!onClearAvatar) return;
    setError("");
    try {
      const updated = await onClearAvatar();
      if (updated) setAvatarPath(updated.avatarPath);
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : String(cause));
    }
  }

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

        <section>
          <h3 className="text-[12px] font-medium text-ink-muted">{t("agents.dialog.model")}</h3>
          {providers.length === 0 ? (
            <p className="mt-2 text-[12px] text-ink-muted">
              {t("agents.dialog.noProviders")}{" "}
              <Link to="/models" className="text-accent-strong underline">
                {t("agents.dialog.noProvidersLink")}
              </Link>{" "}
              {t("agents.dialog.noProvidersAfter")}
            </p>
          ) : (
            <div className="mt-2 grid gap-3 sm:grid-cols-3">
              <label className="block text-[12px] text-ink-muted">
                {t("agents.dialog.provider")}
                <select
                  className="mt-1 w-full rounded-md border border-line bg-canvas px-2 py-1.5 text-[13px] text-ink"
                  value={providerID}
                  onChange={(event) => {
                    setProviderID(event.target.value);
                    setModelID("");
                  }}
                >
                  <option value="">{t("agents.dialog.selectProvider")}</option>
                  {providers.map((provider) => (
                    <option
                      key={provider.id}
                      value={provider.id}
                      disabled={!provider.enabled}
                    >
                      {provider.name}
                      {provider.enabled ? "" : ` (${t("common.disabled")})`}
                    </option>
                  ))}
                </select>
              </label>
              <label className="block text-[12px] text-ink-muted">
                {t("agents.dialog.modelLabel")}
                <select
                  className="mt-1 w-full rounded-md border border-line bg-canvas px-2 py-1.5 text-[13px] text-ink"
                  value={modelID}
                  disabled={!providerID || selectedModels.length === 0}
                  onChange={(event) => setModelID(event.target.value)}
                >
                  <option value="">{t("agents.dialog.selectModel")}</option>
                  {selectedModels.map((model) => (
                    <option key={model.id} value={model.id}>
                      {model.displayName || model.modelKey}
                    </option>
                  ))}
                </select>
              </label>
              <label className="block text-[12px] text-ink-muted">
                {t("agents.dialog.thinking")}
                <select
                  className="mt-1 w-full rounded-md border border-line bg-canvas px-2 py-1.5 text-[13px] text-ink"
                  value={thinking}
                  onChange={(event) => setThinking(event.target.value)}
                >
                  {THINKING_LEVELS.map((level) => (
                    <option key={level} value={level}>
                      {level}
                    </option>
                  ))}
                </select>
              </label>
            </div>
          )}
          {providerID && selectedModels.length === 0 && (
            <p className="mt-2 text-[12px] text-[var(--cd-color-warning)]">
              {t("agents.dialog.noEnabledModels")}
            </p>
          )}
        </section>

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
