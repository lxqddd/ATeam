import { useState } from "react";
import { FolderOpen, Package, Stethoscope } from "lucide-react";
import * as DataService from "../../../bindings/github.com/lxqddd/ATeam/internal/api/dataservice";

function errorText(cause: unknown): string {
  return cause instanceof Error ? cause.message : String(cause);
}

export function DataSettings() {
  const [busy, setBusy] = useState("");
  const [error, setError] = useState("");
  const [notice, setNotice] = useState("");

  async function run(action: string, task: () => Promise<string>) {
    setBusy(action);
    setError("");
    setNotice("");
    try {
      const result = await task();
      if (result) setNotice(`已导出到 ${result}`);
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
          打开数据目录
        </button>
        <button
          type="button"
          className="flex items-center gap-1 rounded-md border border-line px-3 py-1.5 text-[12px] text-ink-muted hover:bg-[var(--cd-color-nav-bg)] disabled:opacity-40"
          disabled={busy !== ""}
          onClick={() => void run("export", () => DataService.ExportData())}
        >
          <Package size={13} />
          {busy === "export" ? "导出中…" : "导出全部数据"}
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
          {busy === "diagnostics" ? "生成中…" : "导出诊断包"}
        </button>
      </div>
      <p className="text-[11px] text-ink-subtle">
        完整导出包含数据库、头像、背景与 pi session，不含 API Key 或日志；
        诊断包只包含日志、版本与 schema 信息。
      </p>
    </div>
  );
}
