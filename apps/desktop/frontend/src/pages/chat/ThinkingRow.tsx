import { useState } from "react";
import { Brain, ChevronRight } from "lucide-react";
import { useI18n } from "../../lib/useI18n";
import { thoughtSummary } from "./activity";

export function ThinkingRow({
  text,
  live,
  defaultOpen,
}: {
  text: string;
  live?: boolean;
  defaultOpen?: boolean;
}) {
  const { t } = useI18n();
  const [open, setOpen] = useState(Boolean(defaultOpen));
  const summary = thoughtSummary(text);
  return (
    <div>
      <button
        type="button"
        aria-expanded={open}
        className="group flex min-h-7 w-full items-center gap-1.5 rounded px-1 py-0.5 text-left text-[13px] text-ink-muted hover:text-ink"
        onClick={() => setOpen((value) => !value)}
      >
        <ChevronRight
          size={12}
          className={[
            "shrink-0 text-ink-subtle transition-transform",
            open ? "rotate-90" : "",
          ].join(" ")}
        />
        <Brain size={12} className="shrink-0" />
        <span className={live ? "shrink-0 animate-pulse" : "shrink-0"}>
          {live ? t("transcript.thinkingLive") : t("transcript.thinking")}
        </span>
        {!open && summary && (
          <span className="min-w-0 flex-1 truncate text-[12px] text-ink-subtle">
            {summary}
          </span>
        )}
      </button>
      {open && (
        <div className="ml-4 border-l border-line-subtle pb-1 pl-3">
          <div className="max-h-60 overflow-y-auto whitespace-pre-wrap break-words font-mono text-[12px] leading-relaxed text-ink-muted">
            {text}
          </div>
        </div>
      )}
    </div>
  );
}
