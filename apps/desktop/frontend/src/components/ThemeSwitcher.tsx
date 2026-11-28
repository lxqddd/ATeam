import { THEMES, type ThemePref } from "../lib/theme";
import { useSettingsStore } from "../stores/settings";
import { useThemeStore } from "../stores/theme";

const LABELS: Record<ThemePref, string> = {
  system: "跟随系统",
  light: "浅色",
  dark: "深色",
  sunset: "日落橙",
  cream: "奶油",
  mist: "冷雾",
  ink: "暖墨",
  graphite: "石墨",
};

const ALL: ThemePref[] = ["system", ...THEMES];

export function ThemeSwitcher() {
  const pref = useThemeStore((s) => s.pref);
  const setTheme = useSettingsStore((s) => s.setTheme);

  return (
    <div className="mt-2 grid grid-cols-2 gap-2 md:grid-cols-4">
      {ALL.map((value) => (
        <button
          key={value}
          type="button"
          aria-pressed={pref === value}
          onClick={() => void setTheme(value)}
          className={[
            "rounded-lg border p-2 text-left transition",
            pref === value
              ? "border-accent-strong ring-1 ring-accent-strong"
              : "border-line hover:border-[var(--cd-color-border-strong)]",
          ].join(" ")}
        >
          <div
            data-theme={value === "system" ? undefined : value}
            className="flex h-12 items-end gap-1 rounded-md bg-canvas p-2"
          >
            <span className="h-4 w-4 rounded-full bg-accent" />
            <span className="h-3 w-6 rounded-sm bg-surface" />
            <span className="h-2 w-4 rounded-sm bg-ink-subtle" />
          </div>
          <div className="mt-2 text-xs font-medium text-ink">
            {LABELS[value]}
          </div>
        </button>
      ))}
    </div>
  );
}
