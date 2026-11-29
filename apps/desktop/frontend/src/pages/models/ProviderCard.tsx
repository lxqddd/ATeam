import type { LucideIcon } from "lucide-react";
import {
  FlaskConical,
  KeyRound,
  Pencil,
  Plus,
  RefreshCw,
  Trash2,
} from "lucide-react";
import type { Model, Provider } from "../../../bindings/github.com/lxqddd/ATeam/internal/store/models";
import type { ProviderTestResult } from "../../../bindings/github.com/lxqddd/ATeam/internal/api/models";
import { useI18n } from "../../lib/useI18n";

function IconButton({
  label,
  icon: Icon,
  onClick,
  disabled,
  danger,
}: {
  label: string;
  icon: LucideIcon;
  onClick: () => void;
  disabled?: boolean;
  danger?: boolean;
}) {
  return (
    <button
      type="button"
      aria-label={label}
      title={label}
      disabled={disabled}
      onClick={onClick}
      className={[
        "grid size-7 place-items-center rounded-md border border-line text-ink-muted hover:bg-[var(--cd-color-nav-bg)] disabled:opacity-40",
        danger ? "hover:text-danger" : "",
      ].join(" ")}
    >
      <Icon size={14} />
    </button>
  );
}

export function ProviderCard({
  provider,
  models,
  busy,
  testResult,
  onSetKey,
  onTest,
  onFetch,
  onAddModel,
  onEdit,
  onDelete,
  onToggleProvider,
  onToggleModel,
  onDeleteModel,
}: {
  provider: Provider;
  models: Model[];
  busy: boolean;
  testResult?: ProviderTestResult;
  onSetKey: () => void;
  onTest: () => void;
  onFetch: () => void;
  onAddModel: () => void;
  onEdit: () => void;
  onDelete: () => void;
  onToggleProvider: () => void;
  onToggleModel: (model: Model) => void;
  onDeleteModel: (model: Model) => void;
}) {
  const { t } = useI18n();
  const status = provider.lastTestStatus ?? "";

  return (
    <section className="rounded-xl border border-line bg-surface p-4">
      <header className="flex flex-wrap items-start justify-between gap-3">
        <div className="min-w-0">
          <div className="flex flex-wrap items-center gap-2">
            <h2 className="text-[15px] font-semibold text-ink">{provider.name}</h2>
            <span className="rounded-full bg-[var(--cd-color-neutral-soft)] px-2 py-0.5 text-[11px] text-ink-muted">
              {provider.kind === "preset" ? t("models.card.preset") : t("models.card.custom")}
            </span>
            {!provider.enabled && (
              <span className="rounded-full bg-[var(--cd-color-warning-soft)] px-2 py-0.5 text-[11px] text-[var(--cd-color-warning)]">
                {t("common.disabled")}
              </span>
            )}
          </div>
          <p className="mt-1 truncate font-mono text-[11px] text-ink-subtle">
            {provider.baseUrl || provider.providerKey}
          </p>
          <p className="mt-1 text-[11px] text-ink-subtle">
            {t("models.card.models", { count: models.length })} ·{" "}
            {status === "ok"
              ? t("models.card.testOk", { model: provider.lastTestModel ?? "" })
              : status === "error"
                ? t("models.card.testFailed")
                : t("models.card.untested")}
          </p>
        </div>

        <div className="flex flex-wrap gap-1">
          <IconButton label={t("models.card.setKey")} icon={KeyRound} onClick={onSetKey} disabled={busy} />
          <IconButton
            label={t("models.card.test")}
            icon={FlaskConical}
            onClick={onTest}
            disabled={busy || models.length === 0}
          />
          <IconButton label={t("models.card.fetch")} icon={RefreshCw} onClick={onFetch} disabled={busy} />
          <IconButton label={t("models.card.addModel")} icon={Plus} onClick={onAddModel} disabled={busy} />
          <IconButton label={t("models.card.edit")} icon={Pencil} onClick={onEdit} disabled={busy} />
          <IconButton
            label={t("models.card.delete")}
            icon={Trash2}
            onClick={onDelete}
            disabled={busy}
            danger
          />
          <button
            type="button"
            className="rounded-md border border-line px-2 py-1 text-[11px] text-ink-muted hover:bg-[var(--cd-color-nav-bg)]"
            onClick={onToggleProvider}
            disabled={busy}
          >
            {provider.enabled ? t("common.disable") : t("common.enable")}
          </button>
        </div>
      </header>

      {testResult && (
        <div
          className={[
            "mt-3 rounded-lg border px-3 py-2 text-[12px]",
            testResult.success
              ? "border-[var(--cd-color-success-border)] bg-[var(--cd-color-success-soft)] text-[var(--cd-color-success)]"
              : "border-[var(--cd-color-danger-border)] bg-[var(--cd-color-danger-soft)] text-[var(--cd-color-danger)]",
          ].join(" ")}
        >
          {testResult.success
            ? t("models.test.success", {
                model: testResult.model,
                latency: testResult.latencyMs,
                reply: testResult.reply ?? "",
              })
            : t("models.test.failure", {
                error: testResult.error ?? t("common.unknownError"),
              })}
        </div>
      )}

      <div className="mt-3 divide-y divide-line-subtle rounded-lg border border-line-subtle">
        {models.length === 0 ? (
          <div className="p-3 text-[12px] text-ink-subtle">
            {t("models.card.noModels")}
          </div>
        ) : (
          models.map((model) => (
            <div
              key={model.id}
              className="flex flex-wrap items-center justify-between gap-2 px-3 py-2 text-[12px]"
            >
              <div className="min-w-0">
                <span className="font-mono text-ink">{model.modelKey}</span>
                <span className="ml-2 text-ink-muted">{model.displayName}</span>
                <span className="ml-2 text-ink-subtle">
                  {model.contextWindow} ctx · {model.maxTokens} max
                </span>
                {!model.enabled && (
                  <span className="ml-2 text-[11px] text-[var(--cd-color-warning)]">
                    {t("common.disabled")}
                  </span>
                )}
              </div>
              <div className="flex items-center gap-2">
                <button
                  type="button"
                  className="text-[11px] text-ink-muted hover:text-ink"
                  onClick={() => onToggleModel(model)}
                >
                  {model.enabled ? t("common.disable") : t("common.enable")}
                </button>
                <button
                  type="button"
                  aria-label={t("models.card.deleteModel", { key: model.modelKey })}
                  className="text-[11px] text-ink-subtle hover:text-danger"
                  onClick={() => onDeleteModel(model)}
                >
                  {t("common.delete")}
                </button>
              </div>
            </div>
          ))
        )}
      </div>
    </section>
  );
}
