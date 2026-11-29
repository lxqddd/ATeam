import { beforeEach, describe, expect, it } from "vitest";
import {
  applyBackground,
  initBackgroundFromStorage,
} from "./background";

beforeEach(() => {
  localStorage.clear();
  const root = document.documentElement;
  delete root.dataset.chatBg;
  root.style.removeProperty("--ateam-bg-image");
  root.style.removeProperty("--ateam-bg-dim");
  root.style.removeProperty("--ateam-bg-blur");
});

describe("applyBackground", () => {
  it("sets the background layer and caches it", () => {
    applyBackground({
      path: "/media/backgrounds/bg-1.jpg",
      dim: 0.4,
      blur: 12,
    });

    const root = document.documentElement;
    expect(root.dataset.chatBg).toBe("true");
    expect(root.style.getPropertyValue("--ateam-bg-image")).toBe(
      'url("/media/backgrounds/bg-1.jpg")',
    );
    expect(root.style.getPropertyValue("--ateam-bg-dim")).toBe("0.4");
    expect(root.style.getPropertyValue("--ateam-bg-blur")).toBe("12px");
    expect(localStorage.getItem("ateam.background")).toContain(
      "/media/backgrounds/bg-1.jpg",
    );
  });

  it("clears the layer when the path is empty", () => {
    applyBackground({ path: "/x.jpg", dim: 0.4, blur: 12 });
    applyBackground({ path: "", dim: 0.4, blur: 12 });

    expect(document.documentElement.dataset.chatBg).toBeUndefined();
    expect(localStorage.getItem("ateam.background")).toBeNull();
  });

  it("restores the cached background on startup", () => {
    localStorage.setItem(
      "ateam.background",
      JSON.stringify({ path: "/backgrounds/preset-mist.svg", dim: 0.2, blur: 4 }),
    );

    initBackgroundFromStorage();

    expect(document.documentElement.dataset.chatBg).toBe("true");
    expect(
      document.documentElement.style.getPropertyValue("--ateam-bg-image"),
    ).toContain("/backgrounds/preset-mist.svg");
  });
});
