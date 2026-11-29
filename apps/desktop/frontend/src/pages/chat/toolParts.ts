import type { MessagePart } from "../../lib/events";

export type ToolCallPair = {
  call?: MessagePart;
  result?: MessagePart;
};

export function pairToolParts(parts: MessagePart[]): ToolCallPair[] {
  const pairs: ToolCallPair[] = [];
  const byID = new Map<string, ToolCallPair>();
  for (const part of parts) {
    if (part.type === "toolCall") {
      const pair: ToolCallPair = { call: part };
      pairs.push(pair);
      if (part.id) byID.set(part.id, pair);
    } else if (part.type === "toolResult") {
      const existing = part.id ? byID.get(part.id) : undefined;
      if (existing) existing.result = part;
      else pairs.push({ result: part });
    }
  }
  return pairs;
}

export function mergeToolParts(
  persisted: MessagePart[],
  live: MessagePart[],
): MessagePart[] {
  if (live.length === 0) return persisted;
  const merged = [...persisted];
  const seen = new Set(
    persisted.map((part) => `${part.type}:${part.id ?? part.name ?? ""}`),
  );
  for (const part of live) {
    const key = `${part.type}:${part.id ?? part.name ?? ""}`;
    if (seen.has(key)) continue;
    seen.add(key);
    merged.push(part);
  }
  return merged;
}
