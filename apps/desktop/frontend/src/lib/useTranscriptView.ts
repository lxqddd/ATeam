import { useCallback, useSyncExternalStore } from "react";
import {
  clearTranscriptView,
  getTranscriptViewState,
  setGlobalTranscriptView,
  setTranscriptView,
  subscribeTranscriptView,
  type TranscriptView,
} from "./transcriptView";

function useStateSnapshot() {
  return useSyncExternalStore(
    subscribeTranscriptView,
    getTranscriptViewState,
    getTranscriptViewState,
  );
}

export function useTranscriptView(conversationID: string | null | undefined) {
  const state = useStateSnapshot();
  const view = conversationID
    ? (state.sessions[conversationID] ?? state.global)
    : state.global;
  const hasOverride = conversationID
    ? conversationID in state.sessions
    : false;

  const setView = useCallback(
    (next: TranscriptView) => setTranscriptView(conversationID, next),
    [conversationID],
  );
  const followGlobal = useCallback(
    () => clearTranscriptView(conversationID),
    [conversationID],
  );

  return {
    view,
    globalView: state.global,
    hasOverride,
    setView,
    followGlobal,
  };
}

export function useGlobalTranscriptView() {
  const state = useStateSnapshot();
  return { view: state.global, setView: setGlobalTranscriptView };
}
