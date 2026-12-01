import { ShieldAlert } from "lucide-react";
import { useI18n } from "../../lib/useI18n";
import type { PendingConfirmation } from "./types";

export function ToolConfirmDialog({
  confirmation,
  onResolve,
}: {
  confirmation: PendingConfirmation;
  onResolve: (allow: boolean) => void;
}) {
  const { t } = useI18n();

  return (
    <div
      role="dialog"
      aria-modal="true"
      aria-label={t("chat.confirm.title")}
      className="fixed inset-0 z-50 grid place-items-center bg-black/30 px-4"
    >
      <div className="w-full max-w-sm rounded-xl border border-line bg-surface p-4 shadow-[var(--cd-shadow-lg)]">
        <div className="flex items-center gap-2 text-[14px] font-semibold text-ink">
          <ShieldAlert size={16} />
          {t("chat.confirm.title")}
        </div>
        <p className="mt-2 text-[12px] text-ink-muted">
          {t("chat.confirm.body", { name: confirmation.agentName })}
        </p>
        <div className="mt-4 flex justify-end gap-2">
          <button
            type="button"
            className="rounded-md border border-line px-3 py-1.5 text-[12px] text-ink-muted hover:bg-[var(--cd-color-nav-bg)]"
            onClick={() => onResolve(false)}
          >
            {t("chat.confirm.deny")}
          </button>
          <button
            type="button"
            className="rounded-md bg-accent px-3 py-1.5 text-[12px] text-[var(--cd-color-text-on-accent)]"
            onClick={() => onResolve(true)}
          >
            {t("chat.confirm.allow")}
          </button>
        </div>
      </div>
    </div>
  );
}
