import { useState } from "react";
import { FolderOpen } from "lucide-react";
import * as DataService from "../../../bindings/github.com/lxqddd/ATeam/internal/api/dataservice";
import { useI18n } from "../../lib/useI18n";
import { useSettingsStore } from "../../stores/settings";

function errorText(cause: unknown): string {
  return cause instanceof Error ? cause.message : String(cause);
}

export function AboutSettings() {
  const { t } = useI18n();
  const settings = useSettingsStore((s) => s.settings);
  const [error, setError] = useState("");

  return (
    <div className="mt-3 space-y-2 text-[12px]">
      <div className="flex items-center justify-between gap-3">
        <span className="text-ink-muted">{t("settings.about.version")}</span>
        <span className="text-ink">{settings?.version || "—"}</span>
      </div>
      <div className="flex items-center justify-between gap-3">
        <span className="shrink-0 text-ink-muted">
          {t("settings.about.dataDir")}
        </span>
        <span className="flex min-w-0 items-center gap-2">
          <span
            className="truncate text-ink-subtle"
            title={settings?.dataDir ?? ""}
          >
            {settings?.dataDir || "—"}
          </span>
          <button
            type="button"
            aria-label={t("data.open")}
            title={t("data.open")}
            className="grid size-6 shrink-0 place-items-center rounded text-ink-subtle hover:text-ink"
            onClick={() => {
              setError("");
              void DataService.OpenDataDir().catch((cause) =>
                setError(errorText(cause)),
              );
            }}
          >
            <FolderOpen size={13} />
          </button>
        </span>
      </div>
      <div className="flex items-center justify-between gap-3">
        <span className="text-ink-muted">{t("settings.about.license")}</span>
        <span className="text-ink">{t("settings.about.licenseValue")}</span>
      </div>
      <div className="pt-1">
        <span className="text-ink-muted">
          {t("settings.about.acknowledgements")}
        </span>
        <ul className="mt-1 space-y-0.5 text-ink-subtle">
          <li>{t("settings.about.thanksPi")}</li>
          <li>{t("settings.about.thanksNomi")}</li>
        </ul>
      </div>
      {error && <p className="text-danger">{error}</p>}
    </div>
  );
}
