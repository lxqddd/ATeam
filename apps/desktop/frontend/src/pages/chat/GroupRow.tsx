import { useState } from "react";
import { ChevronRight, CircleAlert, CircleCheck, Loader2 } from "lucide-react";
import { useI18n } from "../../lib/useI18n";
import type { CallGroup } from "./activity";
import { BucketIcon, ToolRow } from "./ToolRow";

export function GroupRow({ group }: { group: CallGroup }) {
  const { t } = useI18n();
  const [open, setOpen] = useState(false);
  if (group.pairs.length === 1) {
    return <ToolRow pair={group.pairs[0]} />;
  }
  const running = group.pairs.some((pair) => !pair.result);
  const failed = group.pairs.some((pair) => pair.result?.isError);
  const label = t(`transcript.group.${group.bucket}`);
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
        <BucketIcon bucket={group.bucket} />
        <span className="min-w-0 flex-1 truncate">
          {t("transcript.groupCount", {
            label,
            count: group.pairs.length,
          })}
        </span>
        {running ? (
          <Loader2 size={12} className="shrink-0 animate-spin text-accent-strong" />
        ) : failed ? (
          <CircleAlert size={12} className="shrink-0 text-danger" />
        ) : (
          <CircleCheck size={12} className="shrink-0 text-success opacity-80" />
        )}
      </button>
      {open && (
        <div className="ml-4 space-y-0.5 border-l border-line-subtle pb-1 pl-3">
          {group.pairs.map((pair, index) => (
            <ToolRow
              key={`${pair.call?.id ?? pair.result?.id ?? index}`}
              pair={pair}
            />
          ))}
        </div>
      )}
    </div>
  );
}
