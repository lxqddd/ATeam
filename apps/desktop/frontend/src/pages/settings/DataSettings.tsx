import { useState } from "react";
import { FolderOpen, Package, Stethoscope } from "lucide-react";
import * as DataService from "../../../bindings/github.com/lxqddd/ATeam/internal/api/dataservice";
import { useI18n } from "../../lib/useI18n";

function errorText(cause: unknown): string {
  return cause instanceof Error ? cause.message : String(cause);
}

export function DataSettings() {
  const { t } = useI18n();
  const [busy, setBusy] = useState("");
  const [error, setError] = useState("");
  const [notice, setNotice] = useState("");

  async function run(action: string, task: () => Promise<string>) {
    setBusy(action);
    setError("");
    setNotice("");
    try {
      const result = await task();
      if (result) setNotice(t("data.exported", { path: result }));
    } catch (cause) {
      setError(errorText(cause));
    } finally {
      setBusy("");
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
      <div className="flex flex-wrap gap-2">
        <button
          type="button"
          className="flex items-center gap-1 rounded-md border border-line px-3 py-1.5 text-[12px] text-ink-muted hover:bg-[var(--cd-color-nav-bg)] disabled:opacity-40"
          disabled={busy !== ""}
          onClick={() => {
            setError("");
            setNotice("");
            void DataService.OpenDataDir().catch((cause) =>
              setError(errorText(cause)),
            );
          }}
        >
          <FolderOpen size={13} />
          {t("data.open")}
        </button>
        <button
          type="button"
          className="flex items-center gap-1 rounded-md border border-line px-3 py-1.5 text-[12px] text-ink-muted hover:bg-[var(--cd-color-nav-bg)] disabled:opacity-40"
          disabled={busy !== ""}
          onClick={() => void run("export", () => DataService.ExportData())}
        >
          <Package size={13} />
          {busy === "export" ? t("data.exporting") : t("data.export")}
        </button>
        <button
          type="button"
          className="flex items-center gap-1 rounded-md border border-line px-3 py-1.5 text-[12px] text-ink-muted hover:bg-[var(--cd-color-nav-bg)] disabled:opacity-40"
          disabled={busy !== ""}
          onClick={() =>
            void run("diagnostics", () => DataService.ExportDiagnostics())
          }
        >
          <Stethoscope size={13} />
          {busy === "diagnostics" ? t("data.generating") : t("data.diagnostics")}
        </button>
      </div>
      <p className="text-[11px] text-ink-subtle">
        {t("data.note")}
      </p>
    </div>
  );
}
