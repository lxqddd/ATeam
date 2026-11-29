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
  const indexByKey = new Map(
    merged.map((part, index) => [
      `${part.type}:${part.id ?? part.name ?? ""}`,
      index,
    ]),
  );
  for (const part of live) {
    const key = `${part.type}:${part.id ?? part.name ?? ""}`;
    const existingIndex = indexByKey.get(key);
    if (existingIndex !== undefined) {
      const existing = merged[existingIndex];
      if (existing.startedAt === undefined && part.startedAt !== undefined) {
        merged[existingIndex] = {
          ...existing,
          startedAt: part.startedAt,
          endedAt: existing.endedAt ?? part.endedAt,
        };
      }
      continue;
    }
    indexByKey.set(key, merged.length);
    merged.push(part);
  }
  return merged;
}
