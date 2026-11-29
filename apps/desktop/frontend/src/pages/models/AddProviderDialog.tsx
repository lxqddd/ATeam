import { useState } from "react";
import { Modal } from "../../components/ui/Modal";

const PRESETS = [
  { key: "deepseek", name: "DeepSeek" },
  { key: "opencode-go", name: "OpenCode Go" },
  { key: "bailian", name: "百炼（DashScope）" },
  { key: "volcano", name: "火山方舟" },
  { key: "openai", name: "OpenAI" },
  { key: "anthropic", name: "Anthropic" },
  { key: "google", name: "Google" },
  { key: "ollama", name: "Ollama" },
  { key: "custom", name: "自定义" },
];

export function AddProviderDialog({
  onClose,
  onPreset,
  onCustom,
  busy,
}: {
  onClose: () => void;
  onPreset: (key: string) => void;
  onCustom: (input: {
    name: string;
    baseUrl: string;
    apiType: string;
  }) => void;
  busy: boolean;
}) {
  const [mode, setMode] = useState<"presets" | "custom">("presets");
  const [name, setName] = useState("");
  const [baseUrl, setBaseUrl] = useState("");
  const [apiType, setApiType] = useState("openai-completions");

  return (
    <Modal title="添加供应商" onClose={onClose}>
      {mode === "presets" ? (
        <>
          <p className="text-[12px] text-ink-muted">
            选择预设会创建供应商，Key 与模型在创建后配置。
          </p>
          <div className="mt-3 grid grid-cols-2 gap-2">
            {PRESETS.map((preset) => (
              <button
                key={preset.key}
                type="button"
                disabled={busy}
                className="rounded-lg border border-line px-3 py-2 text-left text-[13px] hover:border-[var(--cd-color-border-strong)] disabled:opacity-40"
                onClick={() => {
                  if (preset.key === "custom") {
                    setMode("custom");
                  } else {
                    onPreset(preset.key);
                  }
                }}
              >
                {preset.name}
              </button>
            ))}
          </div>
        </>
      ) : (
        <form
          className="space-y-3"
          onSubmit={(event) => {
            event.preventDefault();
            onCustom({ name: name.trim(), baseUrl: baseUrl.trim(), apiType });
          }}
        >
          <label className="block text-[12px] text-ink-muted">
            名称
            <input
              className="mt-1 w-full rounded-md border border-line bg-canvas px-2 py-1.5 text-[13px] text-ink"
              value={name}
              onChange={(event) => setName(event.target.value)}
              placeholder="例如：本地网关"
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
          <div className="flex justify-end gap-2 pt-2">
            <button
              type="button"
              className="rounded-md border border-line px-3 py-1.5 text-[12px] text-ink-muted"
              onClick={() => setMode("presets")}
            >
              返回
            </button>
            <button
              type="submit"
              disabled={busy || !name.trim() || !baseUrl.trim()}
              className="rounded-md bg-accent px-3 py-1.5 text-[12px] text-[var(--cd-color-text-on-accent)] disabled:opacity-40"
            >
              创建
            </button>
          </div>
        </form>
      )}
    </Modal>
  );
}
