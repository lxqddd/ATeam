import { useCallback, useEffect, useState } from "react";
import { Plus, RefreshCw } from "lucide-react";
import * as ProviderService from "../../../bindings/github.com/lxqddd/ATeam/internal/api/providerservice";
import type {
  ModelInput,
  ProviderInput,
  ProviderTestResult,
} from "../../../bindings/github.com/lxqddd/ATeam/internal/api/models";
import type {
  Model,
  Provider,
} from "../../../bindings/github.com/lxqddd/ATeam/internal/store/models";
import { AddProviderDialog } from "./AddProviderDialog";
import { EditProviderDialog } from "./EditProviderDialog";
import { ModelDialog } from "./ModelDialog";
import { ProviderCard } from "./ProviderCard";
import { ProviderKeyDialog } from "./ProviderKeyDialog";

function errorText(cause: unknown): string {
  return cause instanceof Error ? cause.message : String(cause);
}

export function ModelsPage() {
  const [providers, setProviders] = useState<Provider[]>([]);
  const [models, setModels] = useState<Record<string, Model[]>>({});
  const [testResults, setTestResults] = useState<
    Record<string, ProviderTestResult>
  >({});
  const [loading, setLoading] = useState(true);
  const [busy, setBusy] = useState("");
  const [error, setError] = useState("");
  const [notice, setNotice] = useState("");
  const [addOpen, setAddOpen] = useState(false);
  const [keyProvider, setKeyProvider] = useState<Provider | null>(null);
  const [editProvider, setEditProvider] = useState<Provider | null>(null);
  const [modelProvider, setModelProvider] = useState<Provider | null>(null);

  const load = useCallback(async () => {
    try {
      const list = (await ProviderService.ListProviders()) ?? [];
      const pairs = await Promise.all(
        list.map(async (provider) => {
          const rows = (await ProviderService.ListModels(provider.id)) ?? [];
          return [provider.id, rows] as const;
        }),
      );
      setProviders(list);
      setModels(Object.fromEntries(pairs));
      setError("");
    } catch (cause) {
      setError(errorText(cause));
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    const timer = window.setTimeout(() => {
      void load();
    }, 0);
    return () => window.clearTimeout(timer);
  }, [load]);

  async function run(action: string, fn: () => Promise<void>) {
    setBusy(action);
    setError("");
    setNotice("");
    try {
      await fn();
      await load();
    } catch (cause) {
      setError(errorText(cause));
    } finally {
      setBusy("");
    }
  }

  function addPreset(key: string) {
    void run("add", async () => {
      await ProviderService.AddPreset(key);
      setAddOpen(false);
      setNotice("供应商已创建，请设置 Key 并添加模型。");
    });
  }

  function addCustom(input: { name: string; baseUrl: string; apiType: string }) {
    void run("add", async () => {
      await ProviderService.CreateProvider({
        kind: "custom",
        presetKey: "",
        providerKey: "",
        name: input.name,
        baseUrl: input.baseUrl,
        apiType: input.apiType,
        envVar: "",
        compatJson: "",
        enabled: true,
      });
      setAddOpen(false);
      setNotice("供应商已创建，请设置 Key 并添加模型。");
    });
  }

  async function saveKey(provider: Provider, key: string) {
    setBusy("key");
    setError("");
    try {
      await ProviderService.SaveProviderKey(provider.id, key);
      setNotice("Key 已保存到系统钥匙串");
      await load();
    } catch (cause) {
      setError(errorText(cause));
      throw cause;
    } finally {
      setBusy("");
    }
  }

  async function testProvider(provider: Provider) {
    setBusy(`test-${provider.id}`);
    setError("");
    setNotice("");
    try {
      const result = await ProviderService.TestProvider(provider.id);
      setTestResults((prev) => ({ ...prev, [provider.id]: result }));
      await load();
    } catch (cause) {
      setError(errorText(cause));
    } finally {
      setBusy("");
    }
  }

  async function saveModel(input: ModelInput) {
    setBusy("model");
    setError("");
    try {
      await ProviderService.SaveModel(input);
      await load();
    } catch (cause) {
      setError(errorText(cause));
      throw cause;
    } finally {
      setBusy("");
    }
  }

  async function saveProvider(provider: Provider, input: ProviderInput) {
    setBusy("edit");
    setError("");
    try {
      await ProviderService.UpdateProvider(provider.id, input);
      await load();
    } catch (cause) {
      setError(errorText(cause));
      throw cause;
    } finally {
      setBusy("");
    }
  }

  return (
    <div className="h-full overflow-y-auto p-6">
      <div className="flex flex-wrap items-start justify-between gap-3">
        <div>
          <h1 className="text-lg font-semibold">模型供应商</h1>
          <p className="mt-1 text-sm text-ink-muted">
            配置供应商、Key 与模型；测试通过后再给 Agent 使用。
          </p>
        </div>
        <div className="flex gap-2">
          <button
            type="button"
            aria-label="刷新"
            className="grid size-8 place-items-center rounded-md border border-line text-ink-muted hover:bg-[var(--cd-color-nav-bg)]"
            onClick={() => {
              setLoading(true);
              void load();
            }}
          >
            <RefreshCw size={15} />
          </button>
          <button
            type="button"
            className="flex items-center gap-1 rounded-md bg-accent px-3 py-1.5 text-[12px] text-[var(--cd-color-text-on-accent)]"
            onClick={() => setAddOpen(true)}
          >
            <Plus size={14} />
            添加供应商
          </button>
        </div>
      </div>

      {notice && (
        <div className="mt-4 rounded-lg border border-[var(--cd-color-success-border)] bg-[var(--cd-color-success-soft)] px-3 py-2 text-[12px] text-[var(--cd-color-success)]">
          {notice}
        </div>
      )}
      {error && (
        <div className="mt-4 rounded-lg border border-[var(--cd-color-danger-border)] bg-[var(--cd-color-danger-soft)] px-3 py-2 text-[12px] text-[var(--cd-color-danger)]">
          {error}
        </div>
      )}

      {loading ? (
        <div className="mt-6 text-sm text-ink-muted">加载中…</div>
      ) : providers.length === 0 ? (
        <div className="mt-6 rounded-xl border border-dashed border-line p-8 text-center">
          <h2 className="text-sm font-medium">还没有供应商</h2>
          <p className="mt-1 text-[12px] text-ink-muted">
            添加 DeepSeek、OpenCode Go、百炼、火山方舟或自定义供应商。
          </p>
          <button
            type="button"
            className="mt-4 rounded-md bg-accent px-3 py-1.5 text-[12px] text-[var(--cd-color-text-on-accent)]"
            onClick={() => setAddOpen(true)}
          >
            添加第一个供应商
          </button>
        </div>
      ) : (
        <div className="mt-5 space-y-4">
          {providers.map((provider) => (
            <ProviderCard
              key={provider.id}
              provider={provider}
              models={models[provider.id] ?? []}
              busy={busy !== ""}
              testResult={testResults[provider.id]}
              onSetKey={() => setKeyProvider(provider)}
              onTest={() => void testProvider(provider)}
              onFetch={() =>
                void run(`fetch-${provider.id}`, async () => {
                  await ProviderService.FetchModels(provider.id);
                })
              }
              onAddModel={() => setModelProvider(provider)}
              onEdit={() => setEditProvider(provider)}
              onDelete={() =>
                void run(`delete-${provider.id}`, async () => {
                  await ProviderService.DeleteProvider(provider.id);
                })
              }
              onToggleProvider={() =>
                void run(`toggle-${provider.id}`, async () => {
                  await ProviderService.SetProviderEnabled(
                    provider.id,
                    !provider.enabled,
                  );
                })
              }
              onToggleModel={(model) =>
                void run(`model-${model.id}`, async () => {
                  await ProviderService.SetModelEnabled(model.id, !model.enabled);
                })
              }
              onDeleteModel={(model) =>
                void run(`model-${model.id}`, async () => {
                  await ProviderService.DeleteModel(model.id);
                })
              }
            />
          ))}
        </div>
      )}

      {addOpen && (
        <AddProviderDialog
          busy={busy !== ""}
          onClose={() => setAddOpen(false)}
          onPreset={addPreset}
          onCustom={addCustom}
        />
      )}
      {keyProvider && (
        <ProviderKeyDialog
          provider={keyProvider}
          busy={busy !== ""}
          onClose={() => setKeyProvider(null)}
          onSave={(key) => saveKey(keyProvider, key)}
        />
      )}
      {editProvider && (
        <EditProviderDialog
          provider={editProvider}
          busy={busy !== ""}
          onClose={() => setEditProvider(null)}
          onSave={(input) => saveProvider(editProvider, input)}
        />
      )}
      {modelProvider && (
        <ModelDialog
          provider={modelProvider}
          busy={busy !== ""}
          onClose={() => setModelProvider(null)}
          onSave={saveModel}
        />
      )}
    </div>
  );
}
