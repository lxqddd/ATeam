import { Link } from "react-router-dom";
import { useI18n } from "../../lib/useI18n";
import type { Model, Provider } from "../../../bindings/github.com/lxqddd/ATeam/internal/store/models";

const THINKING_LEVELS = [
  "off",
  "minimal",
  "low",
  "medium",
  "high",
  "xhigh",
  "max",
];

export function AgentModelSection({
  providers,
  providerID,
  setProviderID,
  modelID,
  setModelID,
  selectedModels,
  thinking,
  setThinking,
}: {
  providers: Provider[];
  providerID: string;
  setProviderID: (value: string) => void;
  modelID: string;
  setModelID: (value: string) => void;
  selectedModels: Model[];
  thinking: string;
  setThinking: (value: string) => void;
}) {
  const { t } = useI18n();
  return (
    <section>
      <h3 className="text-[12px] font-medium text-ink-muted">{t("agents.dialog.model")}</h3>
      {providers.length === 0 ? (
        <p className="mt-2 text-[12px] text-ink-muted">
          {t("agents.dialog.noProviders")}{" "}
          <Link to="/models" className="text-accent-strong underline">
            {t("agents.dialog.noProvidersLink")}
          </Link>{" "}
          {t("agents.dialog.noProvidersAfter")}
        </p>
      ) : (
        <div className="mt-2 grid gap-3 sm:grid-cols-3">
          <label className="block text-[12px] text-ink-muted">
            {t("agents.dialog.provider")}
            <select
              className="mt-1 w-full rounded-md border border-line bg-canvas px-2 py-1.5 text-[13px] text-ink"
              value={providerID}
              onChange={(event) => {
                setProviderID(event.target.value);
                setModelID("");
              }}
            >
              <option value="">{t("agents.dialog.selectProvider")}</option>
              {providers.map((provider) => (
                <option
                  key={provider.id}
                  value={provider.id}
                  disabled={!provider.enabled}
                >
                  {provider.name}
                  {provider.enabled ? "" : ` (${t("common.disabled")})`}
                </option>
              ))}
            </select>
          </label>
          <label className="block text-[12px] text-ink-muted">
            {t("agents.dialog.modelLabel")}
            <select
              className="mt-1 w-full rounded-md border border-line bg-canvas px-2 py-1.5 text-[13px] text-ink"
              value={modelID}
              disabled={!providerID || selectedModels.length === 0}
              onChange={(event) => setModelID(event.target.value)}
            >
              <option value="">{t("agents.dialog.selectModel")}</option>
              {selectedModels.map((model) => (
                <option key={model.id} value={model.id}>
                  {model.displayName || model.modelKey}
                </option>
              ))}
            </select>
          </label>
          <label className="block text-[12px] text-ink-muted">
            {t("agents.dialog.thinking")}
            <select
              className="mt-1 w-full rounded-md border border-line bg-canvas px-2 py-1.5 text-[13px] text-ink"
              value={thinking}
              onChange={(event) => setThinking(event.target.value)}
            >
              {THINKING_LEVELS.map((level) => (
                <option key={level} value={level}>
                  {level}
                </option>
              ))}
            </select>
          </label>
        </div>
      )}
      {providerID && selectedModels.length === 0 && (
        <p className="mt-2 text-[12px] text-[var(--cd-color-warning)]">
          {t("agents.dialog.noEnabledModels")}
        </p>
      )}
    </section>
  );
}
