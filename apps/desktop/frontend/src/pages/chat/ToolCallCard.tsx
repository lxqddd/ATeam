import { AlertTriangle, ChevronDown, Wrench } from "lucide-react";
import { useI18n } from "../../lib/useI18n";
import type { ToolCallPair } from "./toolParts";

function argumentSummary(value: unknown): string {
  if (!value || typeof value !== "object") {
    return typeof value === "string" ? value : "";
  }
  const record = value as Record<string, unknown>;
  for (const key of ["command", "path", "pattern", "query", "url", "file"]) {
    const field = record[key];
    if (typeof field === "string" && field) return field;
  }
  const text = JSON.stringify(value);
  return text.length > 80 ? `${text.slice(0, 80)}…` : text;
}

function prettyJSON(value: unknown): string {
  if (typeof value === "string") return value;
  try {
    return JSON.stringify(value, null, 2);
  } catch {
    return String(value);
  }
}

export function ToolCallCard({ call, result }: ToolCallPair) {
  const { t } = useI18n();
  const name = call?.name ?? result?.name ?? "tool";
  const summary = call ? argumentSummary(call.arguments) : "";
  const failed = result?.isError;

  return (
    <details className="group rounded-lg border border-line bg-[var(--cd-chat-tool-detail-bg)] text-[12px]">
      <summary className="flex cursor-pointer list-none items-center gap-2 px-2.5 py-2 text-ink-muted">
        <Wrench size={12} className="shrink-0" />
        <span className="font-medium text-ink">{name}</span>
        {summary && (
          <span className="min-w-0 flex-1 truncate font-mono text-[11px] text-ink-subtle">
            {summary}
          </span>
        )}
        <span
          className={[
            "ml-auto shrink-0 rounded-full px-1.5 py-0.5 text-[10px]",
            failed
              ? "bg-[var(--cd-color-danger-soft)] text-danger"
              : result
                ? "bg-[var(--cd-color-success-soft)] text-[var(--cd-color-success)]"
                : "bg-[var(--cd-color-warning-soft)] text-[var(--cd-color-warning)]",
          ].join(" ")}
        >
          {failed
            ? t("tools.failed")
            : result
              ? t("tools.done")
              : t("tools.running")}
        </span>
        <ChevronDown
          size={12}
          className="shrink-0 transition-transform group-open:rotate-180"
        />
      </summary>
      <div className="space-y-2 border-t border-line px-2.5 py-2">
        {call && (
          <div>
            <div className="mb-1 text-[10px] font-medium text-ink-subtle">
              {t("tools.args")}
            </div>
            <pre className="max-h-48 overflow-auto whitespace-pre-wrap break-all rounded bg-surface p-2 font-mono text-[11px] text-ink-muted">
              {prettyJSON(call.arguments)}
            </pre>
          </div>
        )}
        <div>
          <div className="mb-1 flex items-center gap-1 text-[10px] font-medium text-ink-subtle">
            {failed && <AlertTriangle size={10} className="text-danger" />}
            {t("tools.result")}
          </div>
          <pre className="max-h-64 overflow-auto whitespace-pre-wrap break-all rounded bg-surface p-2 font-mono text-[11px] text-ink-muted">
            {result?.content || (result ? t("common.noOutput") : t("tools.waiting"))}
          </pre>
        </div>
      </div>
    </details>
  );
}
