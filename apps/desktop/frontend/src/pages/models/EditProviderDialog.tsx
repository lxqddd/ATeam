import { useState } from "react";
import { Modal } from "../../components/ui/Modal";
import type { Provider } from "../../../bindings/github.com/lxqddd/ATeam/internal/store/models";
import type { ProviderInput } from "../../../bindings/github.com/lxqddd/ATeam/internal/api/models";

export function EditProviderDialog({
  provider,
  onClose,
  onSave,
  busy,
}: {
  provider: Provider;
  onClose: () => void;
  onSave: (input: ProviderInput) => Promise<void>;
  busy: boolean;
}) {
  const [name, setName] = useState(provider.name);
  const [baseUrl, setBaseUrl] = useState(provider.baseUrl);
  const [apiType, setApiType] = useState(provider.apiType);
  const [enabled, setEnabled] = useState(provider.enabled);
  const [error, setError] = useState("");
  const preset = provider.kind === "preset";

  async function submit() {
    setError("");
    try {
      await onSave({
        kind: provider.kind,
        presetKey: provider.presetKey ?? "",
        providerKey: provider.providerKey,
        name: name.trim(),
        baseUrl: baseUrl.trim(),
        apiType,
        envVar: provider.envVar,
        compatJson: provider.compatJson ?? "{}",
        enabled,
      });
      onClose();
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : String(cause));
    }
  }

  return (
    <Modal title={`编辑 ${provider.name}`} onClose={onClose}>
      <div className="space-y-3">
        <label className="block text-[12px] text-ink-muted">
          名称
          <input
            className="mt-1 w-full rounded-md border border-line bg-canvas px-2 py-1.5 text-[13px] text-ink"
            value={name}
            onChange={(event) => setName(event.target.value)}
          />
        </label>
        <label className="block text-[12px] text-ink-muted">
          Base URL
          <input
            className="mt-1 w-full rounded-md border border-line bg-canvas px-2 py-1.5 font-mono text-[12px] text-ink disabled:opacity-60"
            value={baseUrl}
            disabled={preset}
            onChange={(event) => setBaseUrl(event.target.value)}
          />
        </label>
        <label className="block text-[12px] text-ink-muted">
          API 类型
          <select
            className="mt-1 w-full rounded-md border border-line bg-canvas px-2 py-1.5 text-[13px] text-ink"
            value={apiType}
            onChange={(event) => setApiType(event.target.value)}
          >
            <option value="openai-completions">openai-completions</option>
            <option value="anthropic-messages">anthropic-messages</option>
            <option value="openai-responses">openai-responses</option>
            <option value="google-generative-ai">google-generative-ai</option>
          </select>
        </label>
        <label className="flex items-center gap-2 text-[12px] text-ink-muted">
          <input
            type="checkbox"
            checked={enabled}
            onChange={(event) => setEnabled(event.target.checked)}
          />
          启用
        </label>
        {error && <p className="text-[12px] text-danger">{error}</p>}
        <div className="flex justify-end gap-2 pt-2">
          <button
            type="button"
            className="rounded-md border border-line px-3 py-1.5 text-[12px] text-ink-muted"
            onClick={onClose}
          >
            取消
          </button>
          <button
            type="button"
            disabled={busy || !name.trim()}
            className="rounded-md bg-accent px-3 py-1.5 text-[12px] text-[var(--cd-color-text-on-accent)] disabled:opacity-40"
            onClick={() => void submit()}
          >
            保存
          </button>
        </div>
      </div>
    </Modal>
  );
}
