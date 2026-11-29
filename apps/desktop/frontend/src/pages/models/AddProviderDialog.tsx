import { useState } from "react";
import { KeyRound } from "lucide-react";
import { Modal } from "../../components/ui/Modal";
import { useI18n } from "../../lib/useI18n";

const PRESETS = [
  { key: "deepseek", name: "DeepSeek" },
  { key: "opencode-go", name: "OpenCode Go" },
  { key: "bailian", name: "models.preset.bailian" },
  { key: "volcano", name: "models.preset.volcano" },
  { key: "openai", name: "OpenAI" },
  { key: "anthropic", name: "Anthropic" },
  { key: "google", name: "Google" },
  { key: "ollama", name: "Ollama" },
  { key: "custom", name: "models.preset.custom" },
];

type CustomInput = {
  name: string;
  baseUrl: string;
  apiType: string;
};

export function AddProviderDialog({
  onClose,
  onPreset,
  onCustom,
  busy,
}: {
  onClose: () => void;
  onPreset: (key: string, apiKey: string) => void;
  onCustom: (input: CustomInput, apiKey: string) => void;
  busy: boolean;
}) {
  const { t } = useI18n();
  const [mode, setMode] = useState<"presets" | "custom">("presets");
  const [selectedPreset, setSelectedPreset] = useState("");
  const [name, setName] = useState("");
  const [baseUrl, setBaseUrl] = useState("");
  const [apiType, setApiType] = useState("openai-completions");
  const [apiKey, setApiKey] = useState("");

  function keyField(optional: boolean) {
    return (
      <label className="mt-3 block text-[12px] text-ink-muted">
        {t("models.addDialog.apiKey")}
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
          {optional ? ` ${t("models.addDialog.ollamaHint")}` : ""}
        </span>
      </label>
    );
  }

  return (
    <Modal title={t("models.addDialog.title")} onClose={onClose}>
      {mode === "presets" ? (
        <>
          <p className="text-[12px] text-ink-muted">
            {t("models.addDialog.hint")}
          </p>
          <div className="mt-3 grid grid-cols-2 gap-2">
            {PRESETS.map((preset) => {
              const custom = preset.key === "custom";
              const selected = selectedPreset === preset.key;
              return (
                <button
                  key={preset.key}
                  type="button"
                  disabled={busy}
                  className={[
                    "rounded-lg border px-3 py-2 text-left text-[13px] disabled:opacity-40",
                    selected
                      ? "border-accent-strong ring-1 ring-accent-strong"
                      : "border-line hover:border-[var(--cd-color-border-strong)]",
                  ].join(" ")}
                  onClick={() => {
                    if (custom) {
                      setSelectedPreset("");
                      setMode("custom");
                    } else {
                      setSelectedPreset(preset.key);
                    }
                  }}
                >
                  {preset.name.includes(".") ? t(preset.name) : preset.name}
                </button>
              );
            })}
          </div>

          {selectedPreset ? (
            <>
              {keyField(selectedPreset === "ollama")}
              <div className="mt-4 flex items-center justify-between gap-2">
                <span className="text-[11px] text-ink-subtle">
                  {t("models.addDialog.selectHint")}
                </span>
                <div className="flex gap-2">
                  <button
                    type="button"
                    className="rounded-md border border-line px-3 py-1.5 text-[12px] text-ink-muted"
                    onClick={onClose}
                  >
                    {t("common.cancel")}
                  </button>
                  <button
                    type="button"
                    disabled={busy}
                    className="flex items-center gap-1 rounded-md bg-accent px-3 py-1.5 text-[12px] text-[var(--cd-color-text-on-accent)] disabled:opacity-40"
                    onClick={() => onPreset(selectedPreset, apiKey)}
                  >
                    <KeyRound size={13} />
                    {t("models.addDialog.create")}
                  </button>
                </div>
              </div>
            </>
          ) : (
            <div className="mt-4 flex justify-end">
              <button
                type="button"
                className="rounded-md border border-line px-3 py-1.5 text-[12px] text-ink-muted"
                onClick={onClose}
              >
                {t("common.cancel")}
              </button>
            </div>
          )}
        </>
      ) : (
        <form
          className="space-y-3"
          onSubmit={(event) => {
            event.preventDefault();
            onCustom(
              { name: name.trim(), baseUrl: baseUrl.trim(), apiType },
              apiKey,
            );
          }}
        >
          <label className="block text-[12px] text-ink-muted">
            {t("models.addDialog.name")}
            <input
              className="mt-1 w-full rounded-md border border-line bg-canvas px-2 py-1.5 text-[13px] text-ink"
              value={name}
              onChange={(event) => setName(event.target.value)}
              placeholder={t("models.addDialog.namePlaceholder")}
              required
            />
          </label>
          <label className="block text-[12px] text-ink-muted">
            Base URL
            <input
              className="mt-1 w-full rounded-md border border-line bg-canvas px-2 py-1.5 font-mono text-[12px] text-ink"
              value={baseUrl}
              onChange={(event) => setBaseUrl(event.target.value)}
              placeholder="https://example.com/v1"
              required
            />
          </label>
          <label className="block text-[12px] text-ink-muted">
            {t("models.addDialog.apiType")}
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
          {keyField(false)}
          <div className="flex justify-end gap-2 pt-2">
            <button
              type="button"
              className="rounded-md border border-line px-3 py-1.5 text-[12px] text-ink-muted"
              onClick={() => setMode("presets")}
            >
              {t("models.addDialog.back")}
            </button>
            <button
              type="submit"
              disabled={busy || !name.trim() || !baseUrl.trim()}
              className="rounded-md bg-accent px-3 py-1.5 text-[12px] text-[var(--cd-color-text-on-accent)] disabled:opacity-40"
            >
              {t("models.addDialog.create")}
            </button>
          </div>
        </form>
      )}
    </Modal>
  );
}
