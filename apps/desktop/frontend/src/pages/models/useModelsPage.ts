import { useCallback, useEffect, useState } from "react";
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
import { useI18n } from "../../lib/useI18n";

function errorText(cause: unknown): string {
  return cause instanceof Error ? cause.message : String(cause);
}

export function useModelsPage() {
  const { t } = useI18n();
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

  function createProvider(action: () => Promise<Provider>, apiKey: string) {
    void (async () => {
      setBusy("add");
      setError("");
      setNotice("");
      let provider: Provider;
      try {
        provider = await action();
      } catch (cause) {
        setError(errorText(cause));
        setBusy("");
        return;
      }
      let keyError = "";
      let fetchError = "";
      let fetchedCount = 0;
      const trimmedKey = apiKey.trim();
      if (trimmedKey) {
        try {
          await ProviderService.SaveProviderKey(provider.id, trimmedKey);
          try {
            fetchedCount =
              (await ProviderService.FetchModels(provider.id))?.length ?? 0;
          } catch (cause) {
            fetchError = errorText(cause);
          }
        } catch (cause) {
          keyError = errorText(cause);
        }
      }
      setAddOpen(false);
      await load();
      setBusy("");
      if (keyError) {
        setError(keyError);
      } else if (fetchError) {
        setNotice(t("models.notice.createdWithKey"));
        setError(t("models.notice.fetchFailed", { error: fetchError }));
      } else if (fetchedCount > 0) {
        setNotice(
          t("models.notice.createdWithKeyAndModels", { count: fetchedCount }),
        );
      } else {
        setNotice(
          t(trimmedKey ? "models.notice.createdWithKey" : "models.notice.created"),
        );
      }
    })();
  }

  function addPreset(key: string, apiKey: string) {
    createProvider(() => ProviderService.AddPreset(key), apiKey);
  }

  function addCustom(
    input: { name: string; baseUrl: string; apiType: string },
    apiKey: string,
  ) {
    createProvider(
      () =>
        ProviderService.CreateProvider({
          kind: "custom",
          presetKey: "",
          providerKey: "",
          name: input.name,
          baseUrl: input.baseUrl,
          apiType: input.apiType,
          envVar: "",
          compatJson: "",
          enabled: true,
        }),
      apiKey,
    );
  }

  async function saveKey(provider: Provider, key: string) {
    setBusy("key");
    setError("");
    try {
      await ProviderService.SaveProviderKey(provider.id, key);
      setNotice(t("models.notice.keySaved"));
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
      let available = models[provider.id] ?? [];
      if (!available.some((model) => model.enabled)) {
        const fetched = (await ProviderService.FetchModels(provider.id)) ?? [];
        available = fetched;
        if (!available.some((model) => model.enabled)) {
          setError(t("models.test.noModels"));
          return;
        }
        await load();
      }
      const result = await ProviderService.TestProvider(provider.id);
      setTestResults((prev) => ({ ...prev, [provider.id]: result }));
      await load();
    } catch (cause) {
      setError(errorText(cause));
    } finally {
      setBusy("");
    }
  }

  async function saveModel(input: ModelInput, apiKey: string) {
    setBusy("model");
    setError("");
    try {
      await ProviderService.SaveModel(input);
      if (apiKey.trim()) {
        await ProviderService.SaveProviderKey(input.providerId, apiKey.trim());
      }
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

  function fetchModels(provider: Provider) {
    void run(`fetch-${provider.id}`, async () => {
      await ProviderService.FetchModels(provider.id);
    });
  }

  function deleteProvider(provider: Provider) {
    void run(`delete-${provider.id}`, async () => {
      await ProviderService.DeleteProvider(provider.id);
    });
  }

  function toggleProvider(provider: Provider) {
    void run(`toggle-${provider.id}`, async () => {
      await ProviderService.SetProviderEnabled(provider.id, !provider.enabled);
    });
  }

  function toggleModel(model: Model) {
    void run(`model-${model.id}`, async () => {
      await ProviderService.SetModelEnabled(model.id, !model.enabled);
    });
  }

  function deleteModel(model: Model) {
    void run(`model-${model.id}`, async () => {
      await ProviderService.DeleteModel(model.id);
    });
  }

  return {
    t,
    providers,
    models,
    testResults,
    loading,
    busy,
    error,
    notice,
    addOpen,
    keyProvider,
    editProvider,
    modelProvider,
    setAddOpen,
    setKeyProvider,
    setEditProvider,
    setModelProvider,
    setLoading,
    load,
    addPreset,
    addCustom,
    saveKey,
    testProvider,
    saveModel,
    saveProvider,
    fetchModels,
    deleteProvider,
    toggleProvider,
    toggleModel,
    deleteModel,
  };
}
