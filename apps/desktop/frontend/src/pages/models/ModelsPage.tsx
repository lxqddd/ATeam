import { Plus, RefreshCw } from "lucide-react";
import { AddProviderDialog } from "./AddProviderDialog";
import { EditProviderDialog } from "./EditProviderDialog";
import { ModelDialog } from "./ModelDialog";
import { ProviderCard } from "./ProviderCard";
import { ProviderKeyDialog } from "./ProviderKeyDialog";
import { useModelsPage } from "./useModelsPage";

export function ModelsPage() {
  const {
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
  } = useModelsPage();

  return (
    <div className="h-full overflow-y-auto p-6">
      <div className="flex flex-wrap items-start justify-between gap-3">
        <div>
          <h1 className="text-lg font-semibold">{t("models.title")}</h1>
          <p className="mt-1 text-sm text-ink-muted">
            {t("models.subtitle")}
          </p>
        </div>
        <div className="flex gap-2">
          <button
            type="button"
            aria-label={t("common.refresh")}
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
            {t("models.add")}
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
        <div className="mt-6 text-sm text-ink-muted">{t("common.loading")}</div>
      ) : providers.length === 0 ? (
        <div className="mt-6 rounded-xl border border-dashed border-line p-8 text-center">
          <h2 className="text-sm font-medium">{t("models.empty.title")}</h2>
          <p className="mt-1 text-[12px] text-ink-muted">
            {t("models.empty.body")}
          </p>
          <button
            type="button"
            className="mt-4 rounded-md bg-accent px-3 py-1.5 text-[12px] text-[var(--cd-color-text-on-accent)]"
            onClick={() => setAddOpen(true)}
          >
            {t("models.empty.action")}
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
              onFetch={() => fetchModels(provider)}
              onAddModel={() => setModelProvider(provider)}
              onEdit={() => setEditProvider(provider)}
              onDelete={() => deleteProvider(provider)}
              onToggleProvider={() => toggleProvider(provider)}
              onToggleModel={(model) => toggleModel(model)}
              onDeleteModel={(model) => deleteModel(model)}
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
