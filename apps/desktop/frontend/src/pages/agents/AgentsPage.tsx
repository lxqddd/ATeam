import { useCallback, useEffect, useState } from "react";
import { Plus, RefreshCw } from "lucide-react";
import * as AgentService from "../../../bindings/github.com/lxqddd/ATeam/internal/api/agentservice";
import * as ProviderService from "../../../bindings/github.com/lxqddd/ATeam/internal/api/providerservice";
import type { AgentInput } from "../../../bindings/github.com/lxqddd/ATeam/internal/api/models";
import type {
  Agent,
  Model,
  Provider,
} from "../../../bindings/github.com/lxqddd/ATeam/internal/store/models";
import { useI18n } from "../../lib/useI18n";
import { AgentCard } from "./AgentCard";
import { AgentDialog } from "./AgentDialog";

function errorText(cause: unknown): string {
  return cause instanceof Error ? cause.message : String(cause);
}

type DialogState =
  | { mode: "new" }
  | { mode: "edit"; agent: Agent }
  | null;

export function AgentsPage() {
  const { t } = useI18n();
  const [agents, setAgents] = useState<Agent[]>([]);
  const [providers, setProviders] = useState<Provider[]>([]);
  const [models, setModels] = useState<Record<string, Model[]>>({});
  const [loading, setLoading] = useState(true);
  const [busy, setBusy] = useState("");
  const [error, setError] = useState("");
  const [notice, setNotice] = useState("");
  const [dialog, setDialog] = useState<DialogState>(null);

  const load = useCallback(async () => {
    try {
      const [agentRows, providerRows] = await Promise.all([
        AgentService.ListAgents(),
        ProviderService.ListProviders(),
      ]);
      const list = agentRows ?? [];
      const providerList = providerRows ?? [];
      const pairs = await Promise.all(
        providerList.map(async (provider) => {
          const rows = (await ProviderService.ListModels(provider.id)) ?? [];
          return [provider.id, rows] as const;
        }),
      );
      setAgents(list);
      setProviders(providerList);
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

  async function saveAgent(input: AgentInput) {
    setBusy("save");
    setError("");
    setNotice("");
    try {
      if (dialog?.mode === "edit") {
        await AgentService.UpdateAgent(dialog.agent.id, input);
      } else {
        await AgentService.CreateAgent(input);
      }
      await load();
    } catch (cause) {
      setError(errorText(cause));
      throw cause;
    } finally {
      setBusy("");
    }
  }

  async function pickAvatar(agent: Agent): Promise<Agent | null> {
    setBusy("avatar");
    setError("");
    try {
      const updated = await AgentService.PickAvatar(agent.id);
      await load();
      return updated;
    } catch (cause) {
      setError(errorText(cause));
      throw cause;
    } finally {
      setBusy("");
    }
  }

  async function clearAvatar(agent: Agent): Promise<Agent | null> {
    setBusy("avatar");
    setError("");
    try {
      const updated = await AgentService.ClearAvatar(agent.id);
      await load();
      return updated;
    } catch (cause) {
      setError(errorText(cause));
      throw cause;
    } finally {
      setBusy("");
    }
  }

  function modelFor(agent: Agent): Model | undefined {
    for (const provider of providers) {
      const found = (models[provider.id] ?? []).find(
        (model) => model.id === agent.modelId,
      );
      if (found) return found;
    }
    return undefined;
  }

  return (
    <div className="h-full overflow-y-auto p-6">
      <div className="flex flex-wrap items-start justify-between gap-3">
        <div>
          <h1 className="text-lg font-semibold">{t("nav.agents")}</h1>
          <p className="mt-1 text-sm text-ink-muted">
            {t("agents.subtitle")}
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
            onClick={() => setDialog({ mode: "new" })}
          >
            <Plus size={14} />
            {t("agents.new")}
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
      ) : agents.length === 0 ? (
        <div className="mt-6 rounded-xl border border-dashed border-line p-8 text-center">
          <h2 className="text-sm font-medium">{t("agents.empty.title")}</h2>
          <p className="mt-1 text-[12px] text-ink-muted">
            {t("agents.empty.body")}
          </p>
          <button
            type="button"
            className="mt-4 rounded-md bg-accent px-3 py-1.5 text-[12px] text-[var(--cd-color-text-on-accent)]"
            onClick={() => setDialog({ mode: "new" })}
          >
            {t("agents.empty.action")}
          </button>
        </div>
      ) : (
        <div className="mt-5 grid gap-4 md:grid-cols-2 xl:grid-cols-3">
          {agents.map((agent) => (
            <AgentCard
              key={agent.id}
              agent={agent}
              model={modelFor(agent)}
              busy={busy !== ""}
              onEdit={() => setDialog({ mode: "edit", agent })}
              onDuplicate={() =>
                void run(`duplicate-${agent.id}`, async () => {
                  await AgentService.DuplicateAgent(agent.id);
                  setNotice(t("common.copiedAgent"));
                })
              }
              onDelete={() =>
                void run(`delete-${agent.id}`, async () => {
                  await AgentService.DeleteAgent(agent.id);
                })
              }
              onToggle={() =>
                void run(`toggle-${agent.id}`, async () => {
                  await AgentService.SetAgentEnabled(agent.id, !agent.enabled);
                })
              }
              onPickAvatar={() => {
                void pickAvatar(agent);
              }}
              onClearAvatar={() => {
                void clearAvatar(agent);
              }}
            />
          ))}
        </div>
      )}

      {dialog && (
        <AgentDialog
          agent={dialog.mode === "edit" ? dialog.agent : undefined}
          providers={providers}
          modelsByProvider={models}
          busy={busy !== ""}
          onClose={() => setDialog(null)}
          onSave={saveAgent}
          onPickAvatar={
            dialog.mode === "edit"
              ? () => pickAvatar(dialog.agent)
              : undefined
          }
          onClearAvatar={
            dialog.mode === "edit"
              ? () => clearAvatar(dialog.agent)
              : undefined
          }
        />
      )}
    </div>
  );
}
