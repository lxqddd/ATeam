import { useState } from "react";
import { ImagePlus, Trash2, Upload } from "lucide-react";
import type { AppSettings } from "../../lib/api";
import { useI18n } from "../../lib/useI18n";
import { applyBackground } from "../../lib/background";
import { useSettingsStore } from "../../stores/settings";

const PRESETS = [
  { path: "/backgrounds/preset-sunset.svg", key: "bg.sunset" },
  { path: "/backgrounds/preset-mist.svg", key: "bg.mist" },
  { path: "/backgrounds/preset-ink.svg", key: "bg.ink" },
];

function errorText(cause: unknown): string {
  return cause instanceof Error ? cause.message : String(cause);
}

export function BackgroundSetting({ settings }: { settings: AppSettings }) {
  const { t } = useI18n();
  const chooseBackground = useSettingsStore((s) => s.chooseBackground);
  const applyPreset = useSettingsStore((s) => s.useBackgroundPreset);
  const removeBackground = useSettingsStore((s) => s.removeBackground);
  const updateBackgroundStyle = useSettingsStore(
    (s) => s.updateBackgroundStyle,
  );

  const [dim, setDim] = useState(settings.backgroundDim ?? 0.35);
  const [blur, setBlur] = useState(settings.backgroundBlur ?? 8);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");

  const hasBackground = Boolean(settings.backgroundPath);

  async function run(action: () => Promise<void>) {
    setBusy(true);
    setError("");
    try {
      await action();
    } catch (cause) {
      setError(errorText(cause));
    } finally {
      setBusy(false);
    }
  }

  function preview(nextDim: number, nextBlur: number) {
    if (!settings.backgroundPath) return;
    applyBackground({
      path: settings.backgroundPath,
      dim: nextDim,
      blur: nextBlur,
    });
  }

  function persistStyle() {
    void run(() => updateBackgroundStyle(dim, blur));
  }

  return (
    <div className="mt-3 space-y-3">
      {error && (
        <div className="rounded-md border border-[var(--cd-color-danger-border)] bg-[var(--cd-color-danger-soft)] px-3 py-2 text-[12px] text-danger">
          {error}
        </div>
      )}

      <div className="grid grid-cols-4 gap-2">
        <button
          type="button"
          className={[
            "overflow-hidden rounded-lg border text-left text-[11px]",
            !hasBackground
              ? "border-accent-strong ring-1 ring-accent-strong"
              : "border-line hover:border-ink-subtle",
          ].join(" ")}
          onClick={() => void run(removeBackground)}
          disabled={busy}
        >
          <span className="grid h-16 place-items-center bg-[var(--cd-color-surface-sunken)] text-ink-subtle">
            <Trash2 size={16} />
          </span>
          <span className="block px-2 py-1 text-ink-muted">{t("bg.none")}</span>
        </button>
        {PRESETS.map((preset) => {
          const selected = settings.backgroundPath === preset.path;
          return (
            <button
              key={preset.path}
              type="button"
              className={[
                "overflow-hidden rounded-lg border text-left text-[11px]",
                selected
                  ? "border-accent-strong ring-1 ring-accent-strong"
                  : "border-line hover:border-ink-subtle",
              ].join(" ")}
              onClick={() => void run(() => applyPreset(preset.path))}
              disabled={busy}
            >
              <span
                className="block h-16 bg-cover bg-center"
                style={{ backgroundImage: `url("${preset.path}")` }}
              />
              <span className="block px-2 py-1 text-ink-muted">
                {t(preset.key)}
              </span>
            </button>
          );
        })}
      </div>

      <div className="flex flex-wrap items-center gap-2">
        <button
          type="button"
          className="flex items-center gap-1 rounded-md border border-line px-3 py-1.5 text-[12px] text-ink-muted hover:bg-[var(--cd-color-nav-bg)] disabled:opacity-40"
          onClick={() => void run(chooseBackground)}
          disabled={busy}
        >
          <Upload size={13} />
          {t("bg.upload")}
        </button>
        {hasBackground && (
          <button
            type="button"
            className="flex items-center gap-1 rounded-md border border-line px-3 py-1.5 text-[12px] text-ink-muted hover:text-danger"
            onClick={() => void run(removeBackground)}
            disabled={busy}
          >
            <Trash2 size={13} />
            {t("bg.clear")}
          </button>
        )}
        <span className="flex items-center gap-1 text-[11px] text-ink-subtle">
          <ImagePlus size={12} />
          {t("bg.limit")}
        </span>
      </div>

      <label className="block">
        <span className="flex items-center justify-between text-[12px] text-ink-muted">
          <span>{t("bg.dim")}</span>
          <span className="text-[11px] text-ink-subtle">
            {Math.round(dim * 100)}%
          </span>
        </span>
        <input
          type="range"
          min={0}
          max={80}
          step={1}
          value={Math.round(dim * 100)}
          disabled={!hasBackground}
          className="mt-1 w-full accent-[var(--cd-color-accent-strong)]"
          onChange={(event) => {
            const next = Number(event.target.value) / 100;
            setDim(next);
            preview(next, blur);
          }}
          onPointerUp={persistStyle}
          onKeyUp={persistStyle}
          onBlur={persistStyle}
        />
      </label>

      <label className="block">
        <span className="flex items-center justify-between text-[12px] text-ink-muted">
          <span>{t("bg.blur")}</span>
          <span className="text-[11px] text-ink-subtle">{blur}px</span>
        </span>
        <input
          type="range"
          min={0}
          max={30}
          step={1}
          value={blur}
          disabled={!hasBackground}
          className="mt-1 w-full accent-[var(--cd-color-accent-strong)]"
          onChange={(event) => {
            const next = Number(event.target.value);
            setBlur(next);
            preview(dim, next);
          }}
          onPointerUp={persistStyle}
          onKeyUp={persistStyle}
          onBlur={persistStyle}
        />
      </label>
    </div>
  );
}
