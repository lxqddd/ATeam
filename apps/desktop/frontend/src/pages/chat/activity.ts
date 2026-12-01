import type { ToolCallPair } from "./toolParts";

export type ActivityStep =
  | { kind: "thinking"; text: string }
  | { kind: "call"; pair: ToolCallPair };

export type ToolBucket = "explore" | "command" | "edit" | "other";

export const TOOL_BUCKETS: readonly ToolBucket[] = [
  "explore",
  "command",
  "edit",
  "other",
];

const EXPLORE = /^(read|grep|find|ls|glob|list|search|view|cat|tree)$/i;
const COMMAND = /^(bash|shell|sh|run|exec|terminal|process)$/i;
const EDIT = /^(edit|write|patch|apply_patch|create|multi_edit|str_replace)/i;

export function bucketOf(name: string | undefined): ToolBucket {
  if (!name) return "other";
  if (EXPLORE.test(name)) return "explore";
  if (COMMAND.test(name)) return "command";
  if (EDIT.test(name)) return "edit";
  return "other";
}

export function buildSteps(
  thinking: string,
  pairs: ToolCallPair[],
): ActivityStep[] {
  const steps: ActivityStep[] = [];
  if (thinking.trim()) steps.push({ kind: "thinking", text: thinking });
  for (const pair of pairs) steps.push({ kind: "call", pair });
  return steps;
}

export interface CallGroup {
  bucket: ToolBucket;
  pairs: ToolCallPair[];
}

/** Group by tool kind, keeping first-appearance order. */
export function groupCalls(pairs: ToolCallPair[]): CallGroup[] {
  const order: ToolBucket[] = [];
  const map = new Map<ToolBucket, ToolCallPair[]>();
  for (const pair of pairs) {
    const bucket = bucketOf(pair.call?.name ?? pair.result?.name);
    const list = map.get(bucket);
    if (list) list.push(pair);
    else {
      map.set(bucket, [pair]);
      order.push(bucket);
    }
  }
  return order.map((bucket) => ({ bucket, pairs: map.get(bucket) ?? [] }));
}

export function argumentSummary(value: unknown): string {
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

export function prettyJSON(value: unknown): string {
  if (typeof value === "string") return value;
  try {
    return JSON.stringify(value, null, 2);
  } catch {
    return String(value);
  }
}

/** One-line thinking summary for the collapsed row: first line, no markup, truncated. */
export function thoughtSummary(text: string, max = 60): string {
  const line =
    text
      .split("\n")
      .map((row) => row.replace(/^\s*(?:[#>*•-]+|\d+[.)])\s+/, "").trim())
      .find(Boolean) ?? "";
  const cleaned = line.replace(/\*\*|__|`/g, "");
  return cleaned.length > max ? `${cleaned.slice(0, max).trimEnd()}…` : cleaned;
}

/** Tool duration in ms, or undefined when start/end timing is missing. */
export function callDuration(pair: ToolCallPair): number | undefined {
  const start = pair.call?.startedAt;
  const end = pair.call?.endedAt ?? pair.result?.endedAt;
  if (start === undefined || end === undefined) return undefined;
  return Math.max(0, end - start);
}

export function formatDuration(ms: number): string {
  if (ms < 1000) {
    const rounded = Math.max(100, Math.round(ms / 100) * 100);
    return `${rounded}ms`;
  }
  const seconds = ms / 1000;
  if (seconds < 10) {
    return `${seconds.toFixed(1).replace(/\.0$/, "")}s`;
  }
  if (seconds < 60) return `${Math.round(seconds)}s`;
  const minutes = Math.floor(seconds / 60);
  const rest = Math.round(seconds % 60);
  return rest > 0
    ? `${minutes}m ${String(rest).padStart(2, "0")}s`
    : `${minutes}m`;
}

export function hasRunningCall(pairs: ToolCallPair[]): boolean {
  return pairs.some((pair) => !pair.result);
}

/** Status line for a run: the latest running tool, else thinking/waiting/text. */
export function currentStepText(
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
