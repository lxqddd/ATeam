import { useEffect, useState } from "react";
import {
  Brain,
  ChevronRight,
  CircleAlert,
  CircleCheck,
  Loader2,
  PencilLine,
  Search,
  Terminal,
  Wrench,
} from "lucide-react";
import type { TranscriptView } from "../../lib/transcriptView";
import { useI18n } from "../../lib/useI18n";
import {
  argumentSummary,
  buildSteps,
  bucketOf,
  callDuration,
  formatDuration,
  groupCalls,
  prettyJSON,
  thoughtSummary,
  type ActivityStep,
  type CallGroup,
  type ToolBucket,
} from "./activity";
import type { ToolCallPair } from "./toolParts";

function useRunElapsed(
  startedAt: number | undefined,
  running: boolean,
  endedAt?: number,
): number | undefined {
  const [now, setNow] = useState(() => Date.now());
  useEffect(() => {
    if (!running) return;
    const timer = window.setInterval(() => setNow(Date.now()), 1000);
    return () => window.clearInterval(timer);
  }, [running]);
  if (startedAt === undefined) return undefined;
  const end = running ? now : endedAt;
  if (end === undefined) return undefined;
  return Math.max(0, end - startedAt);
}

function BucketIcon({ bucket }: { bucket: ToolBucket }) {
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

function ToolRow({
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

function ThinkingRow({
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

function GroupRow({ group }: { group: CallGroup }) {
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

function currentStepText(
  t: (key: string, params?: Record<string, string | number>) => string,
  steps: ActivityStep[],
  hasText: boolean,
): string {
  for (let index = steps.length - 1; index >= 0; index -= 1) {
    const step = steps[index];
    if (step.kind === "call" && !step.pair.result) {
      return t("transcript.current.tool", {
        name: step.pair.call?.name ?? "",
      });
    }
  }
  if (!hasText) {
    const hasThinking = steps.some((step) => step.kind === "thinking");
    return hasThinking
      ? t("transcript.current.thinking")
      : t("transcript.waiting");
  }
  return t("transcript.current.text");
}

function MinimalActivity({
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
