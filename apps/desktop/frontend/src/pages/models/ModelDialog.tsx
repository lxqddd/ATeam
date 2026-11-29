import { useState } from "react";
import { Modal } from "../../components/ui/Modal";
import { useI18n } from "../../lib/useI18n";
import type { Provider } from "../../../bindings/github.com/lxqddd/ATeam/internal/store/models";
import type { ModelInput } from "../../../bindings/github.com/lxqddd/ATeam/internal/api/models";

export function ModelDialog({
  provider,
  onClose,
  onSave,
  busy,
}: {
  provider: Provider;
  onClose: () => void;
  onSave: (input: ModelInput, apiKey: string) => Promise<void>;
  busy: boolean;
}) {
  const { t } = useI18n();
  const [modelKey, setModelKey] = useState("");
  const [displayName, setDisplayName] = useState("");
  const [contextWindow, setContextWindow] = useState("128000");
  const [maxTokens, setMaxTokens] = useState("16384");
  const [reasoning, setReasoning] = useState(false);
  const [apiKey, setApiKey] = useState("");
  const [error, setError] = useState("");

  async function submit() {
    setError("");
    try {
      await onSave(
        {
          providerId: provider.id,
          modelKey: modelKey.trim(),
          displayName: displayName.trim() || modelKey.trim(),
          contextWindow: Number(contextWindow) || 128000,
          maxTokens: Number(maxTokens) || 16384,
          reasoning,
          inputModalities: ["text"],
          costJson: "{}",
          enabled: true,
        },
        apiKey,
      );
      onClose();
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : String(cause));
    }
  }

  return (
    <Modal title={t("models.modelDialog.title", { name: provider.name })} onClose={onClose}>
      <div className="space-y-3">
        <label className="block text-[12px] text-ink-muted">
          {t("models.modelDialog.key")}
          <input
            className="mt-1 w-full rounded-md border border-line bg-canvas px-2 py-1.5 font-mono text-[12px] text-ink"
            value={modelKey}
            onChange={(event) => setModelKey(event.target.value)}
            placeholder="qwen-max"
            required
          />
        </label>
        <label className="block text-[12px] text-ink-muted">
          {t("models.modelDialog.display")}
          <input
            className="mt-1 w-full rounded-md border border-line bg-canvas px-2 py-1.5 text-[13px] text-ink"
            value={displayName}
            onChange={(event) => setDisplayName(event.target.value)}
            placeholder="Qwen Max"
          />
        </label>
        <div className="grid grid-cols-2 gap-3">
          <label className="block text-[12px] text-ink-muted">
            {t("models.modelDialog.context")}
            <input
              type="number"
              className="mt-1 w-full rounded-md border border-line bg-canvas px-2 py-1.5 text-[13px] text-ink"
              value={contextWindow}
              onChange={(event) => setContextWindow(event.target.value)}
            />
          </label>
          <label className="block text-[12px] text-ink-muted">
            {t("models.modelDialog.max")}
            <input
              type="number"
              className="mt-1 w-full rounded-md border border-line bg-canvas px-2 py-1.5 text-[13px] text-ink"
              value={maxTokens}
              onChange={(event) => setMaxTokens(event.target.value)}
            />
          </label>
        </div>
        <label className="flex items-center gap-2 text-[12px] text-ink-muted">
          <input
            type="checkbox"
            checked={reasoning}
            onChange={(event) => setReasoning(event.target.checked)}
          />
          {t("models.modelDialog.reasoning")}
        </label>
        <label className="block text-[12px] text-ink-muted">
          {t("models.modelDialog.apiKey")}
          <input
            type="password"
            className="mt-1 w-full rounded-md border border-line bg-canvas px-2 py-1.5 font-mono text-[13px] text-ink"
            value={apiKey}
            onChange={(event) => setApiKey(event.target.value)}
            placeholder={t("models.addDialog.apiKeyPlaceholder")}
            autoComplete="off"
          />
          <span className="mt-1 block text-[11px] text-ink-subtle">
            {t("models.addDialog.keyHint")}
          </span>
        </label>
        {error && <p className="text-[12px] text-danger">{error}</p>}
        <div className="flex justify-end gap-2 pt-2">
          <button
            type="button"
            className="rounded-md border border-line px-3 py-1.5 text-[12px] text-ink-muted"
            onClick={onClose}
          >
            {t("common.cancel")}
          </button>
          <button
            type="button"
            disabled={busy || !modelKey.trim()}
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
