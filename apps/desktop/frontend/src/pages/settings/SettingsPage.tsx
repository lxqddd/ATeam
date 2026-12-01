import { useEffect } from "react";
import { useLocation } from "react-router-dom";
import { ThemeSwitcher } from "../../components/ThemeSwitcher";
import { useI18n } from "../../lib/useI18n";
import { useSettingsStore } from "../../stores/settings";
import { AboutSettings } from "./AboutSettings";
import { BackgroundSetting } from "./BackgroundSetting";
import { DataSettings } from "./DataSettings";
import { DiagnosticsSettings } from "./DiagnosticsSettings";
import { LeadModelSetting } from "./LeadModelSetting";
import { TranscriptViewSetting } from "./TranscriptViewSetting";

export function SettingsPage() {
  const { t, locale } = useI18n();
  const settings = useSettingsStore((s) => s.settings);
  const setLocale = useSettingsStore((s) => s.setLocale);
  const hash = useLocation().hash;

  useEffect(() => {
    const id = hash.replace(/^#/, "");
    if (!id) return;
    document.getElementById(id)?.scrollIntoView?.({
      block: "start",
      behavior: "smooth",
    });
  }, [hash]);

  return (
    <div className="h-full overflow-y-auto p-6">
      <h1 className="text-lg font-semibold">{t("settings.title")}</h1>
      <p className="mt-1 text-sm text-ink-muted">{t("settings.subtitle")}</p>

      <section
        id="appearance"
        className="mt-6 rounded-xl border border-line bg-[var(--cd-settings-card-bg)] p-4"
      >
        <h2 className="text-sm font-medium">{t("theme.appearance")}</h2>
        <p className="mt-1 text-xs text-ink-muted">{t("theme.hint")}</p>
        <ThemeSwitcher />
      </section>

      <section className="mt-4 rounded-xl border border-line bg-[var(--cd-settings-card-bg)] p-4">
        <h2 className="text-sm font-medium">{t("transcript.title")}</h2>
        <p className="mt-1 text-xs text-ink-muted">{t("transcript.hint")}</p>
        <TranscriptViewSetting />
      </section>

      <section className="mt-4 rounded-xl border border-line bg-[var(--cd-settings-card-bg)] p-4">
        <h2 className="text-sm font-medium">{t("bg.title")}</h2>
        <p className="mt-1 text-xs text-ink-muted">{t("bg.hint")}</p>
        {settings ? (
          <BackgroundSetting settings={settings} />
        ) : (
          <p className="mt-3 text-[12px] text-ink-subtle">
            {t("common.loading")}
          </p>
        )}
      </section>

      <section className="mt-4 rounded-xl border border-line bg-[var(--cd-settings-card-bg)] p-4">
        <h2 className="text-sm font-medium">{t("language.title")}</h2>
        <p className="mt-1 text-xs text-ink-muted">{t("language.hint")}</p>
        <div className="mt-2 inline-flex rounded-lg border border-line p-0.5">
          {(["zh-CN", "en-US"] as const).map((value) => (
            <button
              key={value}
              type="button"
              aria-pressed={locale === value}
              className={[
                "rounded-md px-3 py-1 text-[12px]",
                locale === value
                  ? "bg-[var(--cd-color-nav-bg)] text-ink"
                  : "text-ink-muted",
              ].join(" ")}
              onClick={() => void setLocale(value)}
            >
              {value === "zh-CN" ? t("language.zh") : t("language.en")}
            </button>
          ))}
        </div>
      </section>

      <section
        id="lead"
        className="mt-4 rounded-xl border border-line bg-[var(--cd-settings-card-bg)] p-4"
      >
        <h2 className="text-sm font-medium">{t("settings.lead.title")}</h2>
        <p className="mt-1 text-xs text-ink-muted">{t("settings.lead.hint")}</p>
        <LeadModelSetting />
      </section>

      <section
        id="data"
        className="mt-4 rounded-xl border border-line bg-[var(--cd-settings-card-bg)] p-4"
      >
        <h2 className="text-sm font-medium">{t("data.title")}</h2>
        <p className="mt-1 text-xs text-ink-muted">{t("data.hint")}</p>
        <DataSettings />
      </section>

      <section
        id="diagnostics"
        className="mt-4 rounded-xl border border-line bg-[var(--cd-settings-card-bg)] p-4"
      >
        <h2 className="text-sm font-medium">
          {t("settings.diagnostics.title")}
        </h2>
        <p className="mt-1 text-xs text-ink-muted">
          {t("settings.diagnostics.hint")}
        </p>
        <DiagnosticsSettings />
      </section>

      <section
        id="about"
        className="mt-4 rounded-xl border border-line bg-[var(--cd-settings-card-bg)] p-4"
      >
        <h2 className="text-sm font-medium">{t("settings.about.title")}</h2>
        <AboutSettings />
      </section>
    </div>
  );
}
