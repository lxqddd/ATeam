import { useState } from "react";
import { ChevronRight, CircleCheck, Loader2 } from "lucide-react";
import { useI18n } from "../../lib/useI18n";
import {
  formatDuration,
  type ActivityStep,
} from "./activity";
import { ThinkingRow } from "./ThinkingRow";
import { ToolRow } from "./ToolRow";

export function MinimalActivity({
  steps,
  streaming,
  statusText,
  elapsed,
}: {
  steps: ActivityStep[];
  streaming: boolean;
  statusText: string;
  elapsed: number | undefined;
}) {
  const { t } = useI18n();
  const [open, setOpen] = useState(false);
  const summary = streaming
    ? statusText
    : `${t("transcript.steps", { count: steps.length })}${
        elapsed !== undefined ? ` · ${formatDuration(elapsed)}` : ""
      }`;
  return (
    <div className="rounded-lg bg-[var(--cd-chat-hover-bg)]">
      <button
        type="button"
        aria-label={t("transcript.activity")}
        aria-expanded={open}
        className="flex min-h-8 w-full items-center gap-2 px-3 py-1 text-left text-[12px] text-ink-muted hover:text-ink"
        onClick={() => setOpen((value) => !value)}
      >
        <ChevronRight
          size={12}
          className={[
            "shrink-0 text-ink-subtle transition-transform",
            open ? "rotate-90" : "",
          ].join(" ")}
        />
        {streaming ? (
          <Loader2 size={13} className="shrink-0 animate-spin text-accent-strong" />
        ) : (
          <CircleCheck size={13} className="shrink-0 text-success opacity-80" />
        )}
        <span className="min-w-0 flex-1 truncate">{summary}</span>
        {streaming && elapsed !== undefined && elapsed >= 1000 && (
          <span className="shrink-0 font-mono text-[11px] tabular-nums text-ink-subtle">
            {formatDuration(elapsed)}
          </span>
        )}
      </button>
      {open && (
        <div className="ml-4 max-h-80 space-y-0.5 overflow-y-auto border-l border-line-subtle px-3 pb-2">
          {steps.map((step, index) =>
            step.kind === "thinking" ? (
              <ThinkingRow key={`thinking-${index}`} text={step.text} />
            ) : (
              <ToolRow
                key={`call-${step.pair.call?.id ?? step.pair.result?.id ?? index}`}
                pair={step.pair}
              />
            ),
          )}
        </div>
      )}
    </div>
  );
}
