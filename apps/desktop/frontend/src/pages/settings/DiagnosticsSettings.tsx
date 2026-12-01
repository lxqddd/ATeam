import { useState } from "react";
import { Stethoscope } from "lucide-react";
import * as DataService from "../../../bindings/github.com/lxqddd/ATeam/internal/api/dataservice";
import { useI18n } from "../../lib/useI18n";

function errorText(cause: unknown): string {
  return cause instanceof Error ? cause.message : String(cause);
}

export function DiagnosticsSettings() {
  const { t } = useI18n();
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [notice, setNotice] = useState("");

  async function run() {
    setBusy(true);
    setError("");
    setNotice("");
    try {
      const result = await DataService.ExportDiagnostics();
      if (result) setNotice(t("data.exported", { path: result }));
    } catch (cause) {
      setError(errorText(cause));
    } finally {
      setBusy(false);
    }
  }

  return (
    <div className="mt-3 space-y-2">
      {error && (
        <div className="rounded-md border border-[var(--cd-color-danger-border)] bg-[var(--cd-color-danger-soft)] px-3 py-2 text-[12px] text-danger">
          {error}
        </div>
      )}
      {notice && (
        <div className="rounded-md border border-[var(--cd-color-success-border)] bg-[var(--cd-color-success-soft)] px-3 py-2 text-[12px] text-ink-muted">
          {notice}
        </div>
      )}
      <button
        type="button"
        className="flex items-center gap-1 rounded-md border border-line px-3 py-1.5 text-[12px] text-ink-muted hover:bg-[var(--cd-color-nav-bg)] disabled:opacity-40"
        disabled={busy}
        onClick={() => void run()}
      >
        <Stethoscope size={13} />
        {busy ? t("data.generating") : t("data.diagnostics")}
      </button>
      <p className="text-[11px] text-ink-subtle">
        {t("settings.diagnostics.note")}
      </p>
    </div>
  );
}
