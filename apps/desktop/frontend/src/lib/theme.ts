export const THEMES = [
  "light",
  "dark",
  "sunset",
  "cream",
  "mist",
  "ink",
  "graphite",
] as const;

export type ThemeId = (typeof THEMES)[number];
export type ThemePref = "system" | ThemeId;

const DARK: ReadonlySet<ThemeId> = new Set(["dark", "ink", "graphite"]);

export function resolveTheme(pref: ThemePref, prefersDark: boolean): ThemeId {
  if (pref === "system") return prefersDark ? "graphite" : "cream";
  return pref;
}

export function isDark(theme: ThemeId): boolean {
  return DARK.has(theme);
}

export function isValidPref(value: unknown): value is ThemePref {
  return (
    value === "system" ||
    (typeof value === "string" && (THEMES as readonly string[]).includes(value))
  );
}
