const STORAGE_KEY = "ateam.background";

export type BackgroundState = {
  path: string;
  dim: number;
  blur: number;
};

export function clampDim(value: number): number {
  if (!Number.isFinite(value)) return 0.35;
  return Math.min(0.8, Math.max(0, value));
}

export function clampBlur(value: number): number {
  if (!Number.isFinite(value)) return 8;
  return Math.min(30, Math.max(0, Math.round(value)));
}

export function applyBackground(background: BackgroundState) {
  const root = document.documentElement;
  const path = background.path.trim();
  if (!path) {
    delete root.dataset.chatBg;
    root.style.removeProperty("--ateam-bg-image");
    root.style.removeProperty("--ateam-bg-dim");
    root.style.removeProperty("--ateam-bg-blur");
    localStorage.removeItem(STORAGE_KEY);
    return;
  }
  const dim = clampDim(background.dim);
  const blur = clampBlur(background.blur);
  root.dataset.chatBg = "true";
  root.style.setProperty("--ateam-bg-image", `url("${path}")`);
  root.style.setProperty("--ateam-bg-dim", String(dim));
  root.style.setProperty("--ateam-bg-blur", `${blur}px`);
  localStorage.setItem(
    STORAGE_KEY,
    JSON.stringify({ path, dim, blur } satisfies BackgroundState),
  );
}

export function initBackgroundFromStorage() {
  try {
    const raw = localStorage.getItem(STORAGE_KEY);
    if (!raw) return;
    const parsed = JSON.parse(raw) as Partial<BackgroundState>;
    if (typeof parsed.path !== "string" || !parsed.path) return;
    applyBackground({
      path: parsed.path,
      dim: clampDim(Number(parsed.dim)),
      blur: clampBlur(Number(parsed.blur)),
    });
  } catch {
    localStorage.removeItem(STORAGE_KEY);
  }
}
