import { useEffect, useState } from "react";
import { Gauge, RefreshCw } from "lucide-react";
import * as UsageService from "../../../bindings/github.com/lxqddd/ATeam/internal/api/usageservice";
import type { AgentUsage } from "../../../bindings/github.com/lxqddd/ATeam/internal/store/models";
import { Modal } from "../../components/ui/Modal";
import { useI18n } from "../../lib/useI18n";
import {
  formatCompactNumber,
  formatCost as formatCurrency,
  formatNumber,
} from "../../lib/format";

function errorText(cause: unknown): string {
  return cause instanceof Error ? cause.message : String(cause);
}

export function UsageDialog({
  open,
  conversationID,
  agentName,
  refreshKey,
  onClose,
}: {
  open: boolean;
  conversationID: string;
  agentName: (agentID?: string) => string;
  refreshKey: number;
  onClose: () => void;
}) {
  const { t, locale } = useI18n();
  const [usages, setUsages] = useState<AgentUsage[]>([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState("");
  function contextLabelFor(usage: AgentUsage): string {
    if (
      usage.contextPercent == null ||
      usage.contextWindow <= 0 ||
      usage.contextTokens == null
    ) {
      return t("usage.contextUnknown");
    }
    return `${formatCompactNumber(usage.contextTokens, locale)} / ${formatCompactNumber(
      usage.contextWindow,
      locale,
    )} (${formatNumber(usage.contextPercent, locale)}%)`;
  }


  useEffect(() => {
    if (!open || !conversationID) return;
    let cancelled = false;
    const timer = window.setTimeout(() => {
      if (cancelled) return;
      setLoading(true);
      UsageService.ListAgentUsage(conversationID)
        .then((rows) => {
          if (!cancelled) {
            setUsages(rows ?? []);
            setError("");
          }
        })
        .catch((cause) => {
          if (!cancelled) setError(errorText(cause));
        })
        .finally(() => {
          if (!cancelled) setLoading(false);
        });
    }, 0);
    return () => {
      cancelled = true;
      window.clearTimeout(timer);
    };
  }, [open, conversationID, refreshKey]);

  if (!open) return null;

  function reload() {
    setLoading(true);
    setError("");
    UsageService.ListAgentUsage(conversationID)
      .then((rows) => setUsages(rows ?? []))
      .catch((cause) => setError(errorText(cause)))
      .finally(() => setLoading(false));
  }

  const totalTokens = usages.reduce(
    (sum, usage) => sum + usage.totalTokens,
    0,
  );
  const totalCost = usages.reduce((sum, usage) => sum + usage.cost, 0);

  return (
    <Modal title={t("usage.title")} onClose={onClose}>
      <div className="mb-3 flex items-center justify-between">
        <span className="text-[11px] text-ink-subtle">
          {t("usage.totals", {
            tokens: formatCompactNumber(totalTokens, locale),
            cost: formatCurrency(totalCost, locale),
          })}
        </span>
        <button
          type="button"
          aria-label={t("usage.refresh")}
          className="flex items-center gap-1 rounded border border-line px-2 py-1 text-[11px] text-ink-muted hover:bg-[var(--cd-color-nav-bg)]"
          onClick={reload}
        >
          <RefreshCw size={11} />
          {t("common.refresh")}
        </button>
      </div>

      {error && (
        <div className="mb-2 rounded-md border border-[var(--cd-color-danger-border)] bg-[var(--cd-color-danger-soft)] px-3 py-2 text-[12px] text-danger">
          {error}
        </div>
      )}
      {loading && usages.length === 0 && (
        <p className="py-4 text-center text-[12px] text-ink-subtle">{t("common.loading")}</p>
      )}
      {!loading && usages.length === 0 && (
        <p className="rounded-lg border border-dashed border-line px-3 py-4 text-center text-[12px] text-ink-subtle">
          {t("usage.empty")}
        </p>
      )}

      <div className="space-y-2">
        {usages.map((usage) => {
          const percent = usage.contextPercent;
          const barWidth =
            percent == null ? 0 : Math.min(100, Math.max(0, percent));
          const barColor =
            percent != null && percent >= 80
              ? "var(--cd-color-danger)"
              : percent != null && percent >= 60
                ? "var(--cd-color-warning)"
                : "var(--cd-color-accent)";
          return (
            <div
              key={usage.agentId}
              className="rounded-lg border border-line bg-surface px-3 py-2"
            >
              <div className="flex items-center gap-2 text-[12px]">
                <Gauge size={13} className="text-ink-subtle" />
                <span className="font-medium text-ink">
                  {agentName(usage.agentId)}
                </span>
                <span className="ml-auto text-[11px] text-ink-subtle">
                  {formatCompactNumber(usage.totalTokens, locale)} tokens ·{" "}
                  {formatCurrency(usage.cost, locale)}
                </span>
              </div>
              <div className="mt-2 h-1.5 overflow-hidden rounded-full bg-[var(--cd-color-surface-sunken)]">
                <div
                  className="h-full rounded-full"
                  style={{ width: `${barWidth}%`, background: barColor }}
                />
              </div>
              <div className="mt-1 flex items-center justify-between text-[10px] text-ink-subtle">
                <span>{contextLabelFor(usage)}</span>
                <span>
                  {t("usage.input", {
                    value: formatCompactNumber(usage.inputTokens, locale),
                  })}{" "}
                  ·{" "}
                  {t("usage.output", {
                    value: formatCompactNumber(usage.outputTokens, locale),
                  })}
                </span>
              </div>
            </div>
          );
        })}
      </div>
    </Modal>
  );
}
