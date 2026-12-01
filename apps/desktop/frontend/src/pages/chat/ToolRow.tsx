import { useState } from "react";
import {
  ChevronRight,
  CircleAlert,
  CircleCheck,
  Loader2,
  PencilLine,
  Search,
  Terminal,
  Wrench,
} from "lucide-react";
import { useI18n } from "../../lib/useI18n";
import {
  argumentSummary,
  bucketOf,
  callDuration,
  formatDuration,
  prettyJSON,
  type ToolBucket,
} from "./activity";
import type { ToolCallPair } from "./toolParts";

export function BucketIcon({ bucket }: { bucket: ToolBucket }) {
  const Icon =
    bucket === "explore"
      ? Search
      : bucket === "command"
        ? Terminal
        : bucket === "edit"
          ? PencilLine
          : Wrench;
  return <Icon size={12} className="shrink-0" />;
}

function StatusIcon({ pair }: { pair: ToolCallPair }) {
  if (!pair.result) {
    return <Loader2 size={12} className="shrink-0 animate-spin text-accent-strong" />;
  }
  if (pair.result.isError) {
    return <CircleAlert size={12} className="shrink-0 text-danger" />;
  }
  return <CircleCheck size={12} className="shrink-0 text-success opacity-80" />;
}

export function ToolRow({
  pair,
  defaultOpen,
}: {
  pair: ToolCallPair;
  defaultOpen?: boolean;
}) {
  const { t } = useI18n();
  const [open, setOpen] = useState(Boolean(defaultOpen));
  const name = pair.call?.name ?? pair.result?.name ?? "tool";
  const target = argumentSummary(pair.call?.arguments);
  const duration = callDuration(pair);
  const failed = pair.result?.isError;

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
        <BucketIcon bucket={bucketOf(name)} />
        <span className="shrink-0 font-medium">{name}</span>
        {target && (
          <span className="min-w-0 flex-1 truncate font-mono text-[12px] text-ink-subtle">
            {target}
          </span>
        )}
        {duration !== undefined && (
          <span className="ml-auto shrink-0 font-mono text-[11px] tabular-nums text-ink-subtle">
            {formatDuration(duration)}
          </span>
        )}
        <StatusIcon pair={pair} />
      </button>
      {open && (
        <div className="ml-4 space-y-2 border-l border-line-subtle pb-1 pl-3">
          {pair.call && (
            <div>
              <div className="mb-1 text-[10px] font-medium text-ink-subtle">
                {t("tools.args")}
              </div>
              <pre className="max-h-48 overflow-auto whitespace-pre-wrap break-all rounded bg-surface p-2 font-mono text-[11px] text-ink-muted">
                {prettyJSON(pair.call.arguments)}
              </pre>
            </div>
          )}
          <div>
            <div className="mb-1 flex items-center gap-1 text-[10px] font-medium text-ink-subtle">
              {failed && <CircleAlert size={10} className="text-danger" />}
              {t("tools.result")}
            </div>
            <pre className="max-h-64 overflow-auto whitespace-pre-wrap break-all rounded bg-surface p-2 font-mono text-[11px] text-ink-muted">
              {pair.result?.content ||
                (pair.result ? t("common.noOutput") : t("tools.waiting"))}
            </pre>
          </div>
        </div>
      )}
    </div>
  );
}
