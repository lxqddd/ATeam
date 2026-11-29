/**
 * Transcript detail level for conversations. Four views: minimal / normal /
 * thinking / verbose.
 *
 * Two layers of settings:
 * - global default (Settings → Conversation display), used by new or
 *   unconfigured conversations;
 * - per-conversation override (the display menu in the conversation header),
 *   affecting only that conversation.
 *
 * This is a UI preference, not core conversation state; it lives in
 * localStorage on this machine.
 */

export type TranscriptView = "minimal" | "normal" | "thinking" | "verbose";

export const TRANSCRIPT_VIEWS: readonly TranscriptView[] = [
  "minimal",
  "normal",
  "thinking",
  "verbose",
];

export const DEFAULT_TRANSCRIPT_VIEW: TranscriptView = "minimal";

const STORAGE_KEY = "ateam.transcriptView.v1";
/** Keep only the most recent session overrides so storage stays bounded. */
const MAX_SESSIONS = 500;

export interface TranscriptViewState {
  /** Global default. */
  global: TranscriptView;
  /** Per-conversation overrides; a missing key means follow the global default. */
  sessions: Record<string, TranscriptView>;
}

type Listener = () => void;
const listeners = new Set<Listener>();

function isTranscriptView(value: unknown): value is TranscriptView {
  return (
    value === "minimal" ||
    value === "normal" ||
    value === "thinking" ||
    value === "verbose"
  );
}

function parse(raw: string | null): TranscriptViewState {
  const fallback: TranscriptViewState = {
    global: DEFAULT_TRANSCRIPT_VIEW,
    sessions: {},
  };
  if (!raw) return fallback;
  try {
    const parsed = JSON.parse(raw) as unknown;
    if (!parsed || typeof parsed !== "object" || Array.isArray(parsed)) {
      return fallback;
    }
    const obj = parsed as { global?: unknown; sessions?: unknown };
    const global = isTranscriptView(obj.global)
      ? obj.global
      : DEFAULT_TRANSCRIPT_VIEW;
    const sessions: Record<string, TranscriptView> = {};
    if (
      obj.sessions &&
      typeof obj.sessions === "object" &&
      !Array.isArray(obj.sessions)
    ) {
      for (const [key, value] of Object.entries(
        obj.sessions as Record<string, unknown>,
      )) {
        if (key && isTranscriptView(value)) sessions[key] = value;
      }
    }
    return { global, sessions };
  } catch {
    return fallback;
  }
}

// useSyncExternalStore needs a stable snapshot until the store changes
let cache: { raw: string | null; state: TranscriptViewState } = {
  raw: null,
  state: { global: DEFAULT_TRANSCRIPT_VIEW, sessions: {} },
};

/** In-memory copy when localStorage is unavailable; still applies this run. */
let memory: TranscriptViewState | null = null;

export function getTranscriptViewState(): TranscriptViewState {
  if (memory) return memory;
  let raw: string | null = null;
  try {
    if (typeof window !== "undefined" && window.localStorage) {
      raw = window.localStorage.getItem(STORAGE_KEY);
    }
  } catch {
    raw = null;
  }
  if (raw === cache.raw) return cache.state;
  const state = parse(raw);
  cache = { raw, state };
  return state;
}

function writeState(state: TranscriptViewState): void {
  try {
    if (typeof window === "undefined" || !window.localStorage) return;
    window.localStorage.setItem(STORAGE_KEY, JSON.stringify(state));
    memory = null;
  } catch {
    memory = state;
  }
  listeners.forEach((fn) => fn());
}

export function getGlobalTranscriptView(): TranscriptView {
  return getTranscriptViewState().global;
}

export function setGlobalTranscriptView(view: TranscriptView): void {
  if (!isTranscriptView(view)) return;
  const state = getTranscriptViewState();
  if (state.global === view) return;
  writeState({ ...state, global: view });
}

/** Session override, or null when following the global default. */
export function getSessionTranscriptView(
  conversationID: string | null | undefined,
): TranscriptView | null {
  if (!conversationID) return null;
  return getTranscriptViewState().sessions[conversationID] ?? null;
}

/** Effective view: session override first, then the global default. */
export function getTranscriptView(
  conversationID: string | null | undefined,
): TranscriptView {
  return (
    getSessionTranscriptView(conversationID) ?? getGlobalTranscriptView()
  );
}

/** Set a session override; other conversations keep their own choice. */
export function setTranscriptView(
  conversationID: string | null | undefined,
  view: TranscriptView,
): void {
  if (!conversationID || !isTranscriptView(view)) return;
  const state = getTranscriptViewState();
  if (state.sessions[conversationID] === view) return;
  const sessions = { ...state.sessions, [conversationID]: view };
  const keys = Object.keys(sessions);
  if (keys.length > MAX_SESSIONS) {
    for (const key of keys.slice(0, keys.length - MAX_SESSIONS)) {
      delete sessions[key];
    }
  }
  writeState({ ...state, sessions });
}

/** Drop the session override and follow the global default again. */
export function clearTranscriptView(
  conversationID: string | null | undefined,
): void {
  if (!conversationID) return;
  const state = getTranscriptViewState();
  if (!(conversationID in state.sessions)) return;
  const sessions = { ...state.sessions };
  delete sessions[conversationID];
  writeState({ ...state, sessions });
}

export function subscribeTranscriptView(fn: Listener): () => void {
  listeners.add(fn);
  return () => void listeners.delete(fn);
}

/** Test helper: clear the global default and all overrides. */
export function resetTranscriptViewsForTest(): void {
  memory = null;
  try {
    if (typeof window !== "undefined" && window.localStorage) {
      window.localStorage.removeItem(STORAGE_KEY);
    }
  } catch {
    // ignore
  }
  listeners.forEach((fn) => fn());
}
