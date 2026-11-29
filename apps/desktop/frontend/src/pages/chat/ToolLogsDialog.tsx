import { useEffect, useState } from "react";
import { AlertTriangle, RefreshCw, Wrench } from "lucide-react";
import * as ToolService from "../../../bindings/github.com/lxqddd/ATeam/internal/api/toolservice";
import type { ToolLog } from "../../../bindings/github.com/lxqddd/ATeam/internal/store/models";
import { Modal } from "../../components/ui/Modal";

function errorText(cause: unknown): string {
  return cause instanceof Error ? cause.message : String(cause);
}

function timeText(value: string): string {
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return "";
  return date.toLocaleString();
}

export function ToolLogsDialog({
  open,
  conversationID,
  agentName,
  onClose,
}: {
  open: boolean;
  conversationID: string;
  agentName: (agentID?: string) => string;
  onClose: () => void;
}) {
  const [logs, setLogs] = useState<ToolLog[]>([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState("");

  useEffect(() => {
    if (!open || !conversationID) return;
    let cancelled = false;
    const timer = window.setTimeout(() => {
      if (cancelled) return;
      setLoading(true);
      ToolService.ListToolLogs(conversationID)
        .then((rows) => {
          if (!cancelled) setLogs(rows ?? []);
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
  }, [open, conversationID]);

  if (!open) return null;

  function reload() {
    setError("");
    setLoading(true);
    ToolService.ListToolLogs(conversationID)
      .then((rows) => setLogs(rows ?? []))
      .catch((cause) => setError(errorText(cause)))
      .finally(() => setLoading(false));
  }

  return (
    <Modal title="工具日志" onClose={onClose}>
      <div className="mb-2 flex items-center justify-between">
        <span className="text-[11px] text-ink-subtle">
          共 {logs.length} 条 · 仅显示当前会话
        </span>
        <button
          type="button"
          aria-label="刷新工具日志"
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

      {loading && logs.length === 0 && (
        <p className="py-4 text-center text-[12px] text-ink-subtle">加载中…</p>
      )}
      {!loading && logs.length === 0 && (
        <p className="rounded-lg border border-dashed border-line px-3 py-4 text-center text-[12px] text-ink-subtle">
          还没有工具调用记录。
        </p>
      )}

      <div className="space-y-2">
        {logs.map((log) => (
          <details
            key={log.id}
            className="group rounded-lg border border-line bg-surface text-[12px]"
          >
            <summary className="flex cursor-pointer list-none items-center gap-2 px-3 py-2 text-ink-muted">
              <Wrench size={12} className="shrink-0" />
              <span className="font-medium text-ink">{log.toolName}</span>
              <span className="text-[11px] text-ink-subtle">
                {agentName(log.agentId)}
              </span>
              <span className="ml-auto text-[10px] text-ink-subtle">
                {timeText(log.createdAt)}
              </span>
              {log.isError && (
                <span className="flex items-center gap-1 rounded-full bg-[var(--cd-color-danger-soft)] px-1.5 py-0.5 text-[10px] text-danger">
                  <AlertTriangle size={10} />
                  失败
                </span>
              )}
            </summary>
            <div className="space-y-2 border-t border-line px-3 py-2">
              <div>
                <div className="mb-1 text-[10px] font-medium text-ink-subtle">
                  参数
                </div>
                <pre className="max-h-48 overflow-auto whitespace-pre-wrap break-all rounded bg-[var(--cd-color-surface-sunken)] p-2 font-mono text-[11px] text-ink-muted">
                  {log.arguments || "（无参数）"}
                </pre>
              </div>
              <div>
                <div className="mb-1 text-[10px] font-medium text-ink-subtle">
                  结果
                </div>
                <pre className="max-h-64 overflow-auto whitespace-pre-wrap break-all rounded bg-[var(--cd-color-surface-sunken)] p-2 font-mono text-[11px] text-ink-muted">
                  {log.result || "（无输出）"}
                </pre>
              </div>
            </div>
          </details>
        ))}
      </div>
    </Modal>
  );
}
