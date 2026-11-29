import { useState } from "react";
import { Modal } from "../../components/ui/Modal";
import { useI18n } from "../../lib/useI18n";
import type { Provider } from "../../../bindings/github.com/lxqddd/ATeam/internal/store/models";

export function ProviderKeyDialog({
  provider,
  onClose,
  onSave,
  busy,
}: {
  provider: Provider;
  onClose: () => void;
  onSave: (key: string) => Promise<void>;
  busy: boolean;
}) {
  const { t } = useI18n();
  const [key, setKey] = useState("");
  const [saved, setSaved] = useState(false);
  const [error, setError] = useState("");
  const optional = provider.presetKey === "ollama";

  async function submit() {
    setError("");
    try {
      await onSave(key);
      setSaved(true);
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : String(cause));
    }
  }

  return (
    <Modal title={t("models.keyDialog.title", { name: provider.name })} onClose={onClose}>
      <p className="text-[12px] text-ink-muted">
        {t("models.keyDialog.hint")}
        {optional && ` ${t("models.keyDialog.ollamaHint")}`}
      </p>
      <input
        type="password"
        aria-label="API Key"
        className="mt-3 w-full rounded-md border border-line bg-canvas px-2 py-1.5 font-mono text-[13px] text-ink"
        value={key}
        onChange={(event) => setKey(event.target.value)}
        placeholder="sk-..."
        autoFocus
      />
      {error && <p className="mt-2 text-[12px] text-danger">{error}</p>}
      {saved && (
        <p className="mt-2 text-[12px] text-[var(--cd-color-success)]">
          {t("models.keyDialog.saved")}
        </p>
      )}
      <div className="mt-4 flex justify-end gap-2">
        <button
          type="button"
          className="rounded-md border border-line px-3 py-1.5 text-[12px] text-ink-muted"
          onClick={onClose}
        >
          {t("common.close")}
        </button>
        <button
          type="button"
          disabled={busy || !key.trim()}
          className="rounded-md bg-accent px-3 py-1.5 text-[12px] text-[var(--cd-color-text-on-accent)] disabled:opacity-40"
          onClick={() => void submit()}
        >
          {t("common.save")}
        </button>
      </div>
    </Modal>
  );
}
