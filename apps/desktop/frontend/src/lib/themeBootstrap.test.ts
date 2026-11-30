import { beforeEach, describe, expect, it } from "vitest";
import source from "../../public/theme-bootstrap.js?raw";

beforeEach(() => {
  localStorage.clear();
  Object.defineProperty(window, "matchMedia", {
    configurable: true,
    value: (query: string) => ({
      matches: false,
      media: query,
      onchange: null,
      addEventListener() {},
      removeEventListener() {},
      addListener() {},
      removeListener() {},
      dispatchEvent: () => false,
    }),
  });
  const root = document.documentElement;
  delete root.dataset.theme;
  delete root.dataset.chatBg;
  root.classList.remove("dark");
  root.style.colorScheme = "";
  root.style.removeProperty("--ateam-bg-image");
  root.style.removeProperty("--ateam-bg-dim");
  root.style.removeProperty("--ateam-bg-blur");
});

describe("theme bootstrap", () => {
  it("applies the stored theme and background before the app renders", () => {
    localStorage.setItem("ateam.theme", "ink");
    localStorage.setItem(
      "ateam.background",
      JSON.stringify({
        path: "/media/backgrounds/bg-1.jpg",
        dim: 0.4,
        blur: 12,
      }),
    );

    // eslint-disable-next-line no-eval -- run the classic bootstrap in the jsdom window
    window.eval(source);

    const root = document.documentElement;
    expect(root.dataset.theme).toBe("ink");
    expect(root.classList.contains("dark")).toBe(true);
    expect(root.style.colorScheme).toBe("dark");
    expect(root.dataset.chatBg).toBe("true");
    expect(root.style.getPropertyValue("--ateam-bg-image")).toBe(
      'url("/media/backgrounds/bg-1.jpg")',
    );
    expect(root.style.getPropertyValue("--ateam-bg-dim")).toBe("0.4");
    expect(root.style.getPropertyValue("--ateam-bg-blur")).toBe("12px");
  });
});
