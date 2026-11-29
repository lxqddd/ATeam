import { useEffect, useState } from "react";
import { Link } from "react-router-dom";
import * as ProviderService from "../../../bindings/github.com/lxqddd/ATeam/internal/api/providerservice";
import type {
  Model,
  Provider,
} from "../../../bindings/github.com/lxqddd/ATeam/internal/store/models";
import { useSettingsStore } from "../../stores/settings";

function errorText(cause: unknown): string {
  return cause instanceof Error ? cause.message : String(cause);
}

export function LeadModelSetting() {
  const settings = useSettingsStore((state) => state.settings);
  const setLeadModel = useSettingsStore((state) => state.setLeadModel);
  const [providers, setProviders] = useState<Provider[]>([]);
  const [models, setModels] = useState<Record<string, Model[]>>({});
  const [providerID, setProviderID] = useState("");
  const [modelID, setModelID] = useState("");
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [saved, setSaved] = useState(false);

  useEffect(() => {
    let cancelled = false;
    const timer = window.setTimeout(() => {
      void (async () => {
        try {
          const list = (await ProviderService.ListProviders()) ?? [];
          const pairs = await Promise.all(
            list.map(async (provider) => {
              const rows = (await ProviderService.ListModels(provider.id)) ?? [];
              return [provider.id, rows] as const;
            }),
          );
          if (cancelled) return;
          setProviders(list);
          setModels(Object.fromEntries(pairs));
        } catch (cause) {
          if (!cancelled) setError(errorText(cause));
        } finally {
          if (!cancelled) setLoading(false);
        }
      })();
    }, 0);
    return () => {
      cancelled = true;
      window.clearTimeout(timer);
    };
  }, []);

  const leadID = settings?.leadModelId ?? "";
  const leadProvider = providers.find((provider) =>
    (models[provider.id] ?? []).some((model) => model.id === leadID),
  );
  const selectedProvider = providerID || leadProvider?.id || "";
  const selectedModel =
    modelID ||
    (selectedProvider === leadProvider?.id ? leadID : "");
  const selectedModels = (models[selectedProvider] ?? []).filter(
    (model) => model.enabled,
  );
  const leadMissing = leadID !== "" && !leadProvider;

  async function save(id: string) {
    setModelID(id);
    setError("");
    setSaved(false);
    try {
      await setLeadModel(id);
      setSaved(true);
    } catch (cause) {
      setError(errorText(cause));
    }
  }

  if (loading) {
    return <p className="mt-2 text-[12px] text-ink-muted">加载中…</p>;
  }

  if (providers.length === 0) {
    return (
      <p className="mt-2 text-[12px] text-ink-muted">
        还没有供应商。先到{" "}
        <Link to="/models" className="text-accent-strong underline">
          模型供应商
        </Link>{" "}
        添加并配置模型。
      </p>
    );
  }

  return (
    <div className="mt-3 space-y-3">
      <label className="block text-[12px] text-ink-muted">
        供应商
        <select
          className="mt-1 w-full rounded-md border border-line bg-canvas px-2 py-1.5 text-[13px] text-ink"
          value={selectedProvider}
          onChange={(event) => {
            setProviderID(event.target.value);
            setModelID("");
            setSaved(false);
          }}
        >
          <option value="">选择供应商</option>
          {providers.map((provider) => (
            <option
              key={provider.id}
              value={provider.id}
              disabled={!provider.enabled}
            >
              {provider.name}
              {provider.enabled ? "" : "（已停用）"}
            </option>
          ))}
        </select>
      </label>

      <label className="block text-[12px] text-ink-muted">
        模型
        <select
          className="mt-1 w-full rounded-md border border-line bg-canvas px-2 py-1.5 text-[13px] text-ink"
          value={selectedModel}
          disabled={!selectedProvider || selectedModels.length === 0}
          onChange={(event) => void save(event.target.value)}
        >
          <option value="">选择模型</option>
          {selectedModels.map((model) => (
            <option key={model.id} value={model.id}>
              {model.displayName || model.modelKey}
            </option>
          ))}
        </select>
      </label>

      {selectedProvider && selectedModels.length === 0 && (
        <p className="text-[12px] text-[var(--cd-color-warning)]">
          该供应商没有启用模型，请先到模型页拉取或添加。
        </p>
      )}
      {leadMissing && (
        <p className="text-[12px] text-danger">
          当前主 Agent 模型不可用，请重新选择。
        </p>
      )}
      {saved && (
        <p className="text-[12px] text-[var(--cd-color-success)]">已保存</p>
      )}
      {error && <p className="text-[12px] text-danger">{error}</p>}
    </div>
  );
}
