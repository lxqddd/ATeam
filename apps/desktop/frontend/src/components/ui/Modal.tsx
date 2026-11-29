import { useEffect, type ReactNode } from "react";
import { X } from "lucide-react";
import { useI18n } from "../../lib/useI18n";

export function Modal({
  title,
  children,
  onClose,
}: {
  title: string;
  children: ReactNode;
  onClose: () => void;
}) {
  const { t } = useI18n();
  useEffect(() => {
    const onKey = (event: KeyboardEvent) => {
      if (event.key === "Escape") onClose();
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [onClose]);

  return (
    <div
      className="fixed inset-0 z-[var(--cd-z-modal)] flex items-center justify-center bg-[var(--cd-color-overlay)] p-4"
      onMouseDown={onClose}
    >
      <div
        role="dialog"
        aria-modal="true"
        aria-label={title}
        className="max-h-[85vh] w-full max-w-lg overflow-y-auto rounded-[var(--cd-radius-xl)] border border-line bg-[var(--cd-modal-bg)] p-5 shadow-[var(--cd-shadow-lg)]"
        onMouseDown={(event) => event.stopPropagation()}
      >
        <div className="flex items-center justify-between gap-3">
          <h2 className="text-[16px] font-semibold text-ink">{title}</h2>
          <button
            type="button"
            aria-label={t("common.close")}
            className="grid size-7 place-items-center rounded-md text-ink-muted hover:bg-[var(--cd-color-nav-bg)]"
            onClick={onClose}
          >
            <X size={16} />
          </button>
        </div>
        <div className="mt-4">{children}</div>
      </div>
    </div>
  );
}
