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
  const status = provider.lastTestStatus ?? "";

  return (
    <section className="rounded-xl border border-line bg-surface p-4">
      <header className="flex flex-wrap items-start justify-between gap-3">
        <div className="min-w-0">
          <div className="flex flex-wrap items-center gap-2">
            <h2 className="text-[15px] font-semibold text-ink">{provider.name}</h2>
            <span className="rounded-full bg-[var(--cd-color-neutral-soft)] px-2 py-0.5 text-[11px] text-ink-muted">
              {provider.kind === "preset" ? "预设" : "自定义"}
            </span>
            {!provider.enabled && (
              <span className="rounded-full bg-[var(--cd-color-warning-soft)] px-2 py-0.5 text-[11px] text-[var(--cd-color-warning)]">
                已停用
              </span>
            )}
          </div>
          <p className="mt-1 truncate font-mono text-[11px] text-ink-subtle">
            {provider.baseUrl || provider.providerKey}
          </p>
          <p className="mt-1 text-[11px] text-ink-subtle">
            模型 {models.length} ·{" "}
            {status === "ok"
              ? `最近测试通过（${provider.lastTestModel ?? ""}）`
              : status === "error"
                ? "最近测试失败"
                : "未测试"}
          </p>
        </div>

        <div className="flex flex-wrap gap-1">
          <IconButton label="设置 Key" icon={KeyRound} onClick={onSetKey} disabled={busy} />
          <IconButton
            label="测试连通性"
            icon={FlaskConical}
            onClick={onTest}
            disabled={busy || models.length === 0}
          />
          <IconButton label="拉取模型" icon={RefreshCw} onClick={onFetch} disabled={busy} />
          <IconButton label="添加模型" icon={Plus} onClick={onAddModel} disabled={busy} />
          <IconButton label="编辑供应商" icon={Pencil} onClick={onEdit} disabled={busy} />
          <IconButton
            label="删除供应商"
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
            {provider.enabled ? "停用" : "启用"}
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
            ? `测试通过：${testResult.model} · ${testResult.latencyMs}ms · ${testResult.reply ?? ""}`
            : `测试失败：${testResult.error ?? "未知错误"}`}
        </div>
      )}

      <div className="mt-3 divide-y divide-line-subtle rounded-lg border border-line-subtle">
        {models.length === 0 ? (
          <div className="p-3 text-[12px] text-ink-subtle">
            未配置模型。可以拉取模型或手工添加一个。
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
                    已停用
                  </span>
                )}
              </div>
              <div className="flex items-center gap-2">
                <button
                  type="button"
                  className="text-[11px] text-ink-muted hover:text-ink"
                  onClick={() => onToggleModel(model)}
                >
                  {model.enabled ? "停用" : "启用"}
                </button>
                <button
                  type="button"
                  aria-label={`删除模型 ${model.modelKey}`}
                  className="text-[11px] text-ink-subtle hover:text-danger"
                  onClick={() => onDeleteModel(model)}
                >
                  删除
                </button>
              </div>
            </div>
          ))
        )}
      </div>
    </section>
  );
}
