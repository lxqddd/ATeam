import { Loader2 } from "lucide-react";
import type { TranscriptView } from "../../lib/transcriptView";
import { useI18n } from "../../lib/useI18n";
import {
  buildSteps,
  currentStepText,
  formatDuration,
  groupCalls,
} from "./activity";
import { GroupRow } from "./GroupRow";
import { MinimalActivity } from "./MinimalActivity";
import { ThinkingRow } from "./ThinkingRow";
import { ToolRow } from "./ToolRow";
import type { ToolCallPair } from "./toolParts";
import { useRunElapsed } from "./useRunElapsed";

export function RunActivity({
  thinking,
  thinkingLive,
  pairs,
  streaming,
  startedAt,
  endedAt,
  hasText,
  view,
}: {
  thinking: string;
  thinkingLive: boolean;
  pairs: ToolCallPair[];
  streaming: boolean;
  startedAt?: number;
  endedAt?: number;
  hasText: boolean;
  view: TranscriptView;
}) {
  const { t } = useI18n();
  const steps = buildSteps(thinking, pairs);
  const elapsed = useRunElapsed(startedAt, streaming, endedAt);
  if (steps.length === 0) return null;

  if (view === "minimal") {
    return (
      <MinimalActivity
        steps={steps}
        streaming={streaming}
        statusText={currentStepText(t, steps, hasText)}
        elapsed={elapsed}
      />
    );
  }

  return (
    <div className="space-y-1">
      {thinking && (view === "thinking" || view === "verbose") && (
        <ThinkingRow
          text={thinking}
          live={thinkingLive}
          defaultOpen={view === "verbose"}
        />
      )}
      {thinking && view === "normal" && pairs.length === 0 && (
        <ThinkingRow text={thinking} live={thinkingLive} />
      )}
      {view === "verbose" ? (
        pairs.map((pair, index) => (
          <ToolRow
            key={`${pair.call?.id ?? pair.result?.id ?? index}`}
            pair={pair}
            defaultOpen
          />
        ))
      ) : (
        groupCalls(pairs).map((group) => (
          <GroupRow key={group.bucket} group={group} />
        ))
      )}
    </div>
  );
}

export function StreamingStatus({
  thinking,
  pairs,
  streaming,
  startedAt,
  hasText,
}: {
  thinking: string;
  pairs: ToolCallPair[];
  streaming: boolean;
  startedAt?: number;
  hasText: boolean;
}) {
  const { t } = useI18n();
  const steps = buildSteps(thinking, pairs);
  const elapsed = useRunElapsed(startedAt, streaming);
  if (!streaming) return null;
  const statusText = currentStepText(t, steps, hasText);
  return (
    <div className="flex items-center gap-2 py-1 text-[12px] text-ink-muted">
      <Loader2 size={13} className="shrink-0 animate-spin text-accent-strong" />
      {steps.length > 0 && (
        <span className="shrink-0 tabular-nums">
          {t("transcript.stepNumber", { step: steps.length + 1 })} ·
        </span>
      )}
      <span className="min-w-0 flex-1 truncate">{statusText}</span>
      {elapsed !== undefined && elapsed >= 1000 && (
        <span className="shrink-0 font-mono text-[11px] tabular-nums text-ink-subtle">
          {formatDuration(elapsed)}
        </span>
      )}
    </div>
  );
}
