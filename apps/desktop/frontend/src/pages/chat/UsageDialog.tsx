import { useEffect, useState } from "react";
import { Gauge, RefreshCw } from "lucide-react";
import * as UsageService from "../../../bindings/github.com/lxqddd/ATeam/internal/api/usageservice";
import type { AgentUsage } from "../../../bindings/github.com/lxqddd/ATeam/internal/store/models";
import { Modal } from "../../components/ui/Modal";

function errorText(cause: unknown): string {
  return cause instanceof Error ? cause.message : String(cause);
}

function formatTokens(value: number): string {
  if (value >= 1_000_000) return `${(value / 1_000_000).toFixed(1)}M`;
  if (value >= 1_000) return `${(value / 1_000).toFixed(1)}k`;
  return String(value);
}

function formatCost(value: number): string {
  if (value <= 0) return "$0";
  if (value < 0.01) return `$${value.toFixed(4)}`;
  return `$${value.toFixed(2)}`;
}

function contextLabel(usage: AgentUsage): string {
  if (
    usage.contextPercent == null ||
    usage.contextWindow <= 0 ||
    usage.contextTokens == null
  ) {
    return "上下文未知";
  }
  return `${formatTokens(usage.contextTokens)} / ${formatTokens(
    usage.contextWindow,
  )} (${usage.contextPercent.toFixed(0)}%)`;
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
  const [usages, setUsages] = useState<AgentUsage[]>([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState("");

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
    <Modal title="上下文与用量" onClose={onClose}>
      <div className="mb-3 flex items-center justify-between">
        <span className="text-[11px] text-ink-subtle">
          会话合计 {formatTokens(totalTokens)} tokens · {formatCost(totalCost)}
        </span>
        <button
          type="button"
          aria-label="刷新用量"
          className="flex items-center gap-1 rounded border border-line px-2 py-1 text-[11px] text-ink-muted hover:bg-[var(--cd-color-nav-bg)]"
          onClick={reload}
        >
          <RefreshCw size={11} />
          刷新
        </button>
      </div>

      {error && (
        <div className="mb-2 rounded-md border border-[var(--cd-color-danger-border)] bg-[var(--cd-color-danger-soft)] px-3 py-2 text-[12px] text-danger">
          {error}
        </div>
      )}
      {loading && usages.length === 0 && (
        <p className="py-4 text-center text-[12px] text-ink-subtle">加载中…</p>
      )}
      {!loading && usages.length === 0 && (
        <p className="rounded-lg border border-dashed border-line px-3 py-4 text-center text-[12px] text-ink-subtle">
          还没有用量数据。发送消息后会自动记录每个 Agent 的 token 与成本。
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
                  {formatTokens(usage.totalTokens)} tokens ·{" "}
                  {formatCost(usage.cost)}
                </span>
              </div>
              <div className="mt-2 h-1.5 overflow-hidden rounded-full bg-[var(--cd-color-surface-sunken)]">
                <div
                  className="h-full rounded-full"
                  style={{ width: `${barWidth}%`, background: barColor }}
                />
              </div>
              <div className="mt-1 flex items-center justify-between text-[10px] text-ink-subtle">
                <span>{contextLabel(usage)}</span>
                <span>
                  输入 {formatTokens(usage.inputTokens)} · 输出{" "}
                  {formatTokens(usage.outputTokens)}
                </span>
              </div>
            </div>
          );
        })}
      </div>
    </Modal>
  );
}
