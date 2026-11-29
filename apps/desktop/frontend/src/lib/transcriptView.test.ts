import { afterEach, describe, expect, it } from "vitest";
import {
  DEFAULT_TRANSCRIPT_VIEW,
  clearTranscriptView,
  getGlobalTranscriptView,
  getSessionTranscriptView,
  getTranscriptView,
  resetTranscriptViewsForTest,
  setGlobalTranscriptView,
  setTranscriptView,
  subscribeTranscriptView,
} from "./transcriptView";

afterEach(() => {
  resetTranscriptViewsForTest();
});

describe("transcriptView", () => {
  it("defaults to minimal", () => {
    expect(getGlobalTranscriptView()).toBe(DEFAULT_TRANSCRIPT_VIEW);
    expect(getTranscriptView("c1")).toBe("minimal");
  });

  it("persists the global default", () => {
    setGlobalTranscriptView("verbose");
    expect(getGlobalTranscriptView()).toBe("verbose");
    expect(getTranscriptView("c1")).toBe("verbose");
    expect(localStorage.getItem("ateam.transcriptView.v1")).toContain(
      '"global":"verbose"',
    );
  });

  it("lets a conversation override the global default", () => {
    setGlobalTranscriptView("normal");
    setTranscriptView("c1", "thinking");
    expect(getSessionTranscriptView("c1")).toBe("thinking");
    expect(getTranscriptView("c1")).toBe("thinking");
    expect(getTranscriptView("c2")).toBe("normal");
  });

  it("clears an override so the conversation follows global again", () => {
    setGlobalTranscriptView("normal");
    setTranscriptView("c1", "verbose");
    clearTranscriptView("c1");
    expect(getSessionTranscriptView("c1")).toBeNull();
    expect(getTranscriptView("c1")).toBe("normal");
  });

  it("notifies subscribers on change", () => {
    let calls = 0;
    const unsubscribe = subscribeTranscriptView(() => {
      calls += 1;
    });
    setGlobalTranscriptView("thinking");
    setTranscriptView("c1", "verbose");
    clearTranscriptView("c1");
    unsubscribe();
    setGlobalTranscriptView("minimal");
    expect(calls).toBe(3);
  });

  it("ignores invalid stored values", () => {
    localStorage.setItem(
      "ateam.transcriptView.v1",
      JSON.stringify({ global: "loud", sessions: { c1: "normal", c2: 3 } }),
    );
    expect(getGlobalTranscriptView()).toBe("minimal");
    expect(getSessionTranscriptView("c1")).toBe("normal");
    expect(getSessionTranscriptView("c2")).toBeNull();
  });
});
