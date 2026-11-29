import { useI18n } from "../../lib/useI18n";
import { useGlobalTranscriptView } from "../../lib/useTranscriptView";
import { TRANSCRIPT_VIEWS } from "../../lib/transcriptView";

export function TranscriptViewSetting() {
  const { t } = useI18n();
  const { view, setView } = useGlobalTranscriptView();

  return (
    <div
      role="radiogroup"
      aria-label={t("transcript.label")}
      className="mt-2 grid gap-2 sm:grid-cols-2"
    >
      {TRANSCRIPT_VIEWS.map((option) => {
        const selected = view === option;
        return (
          <button
            key={option}
            type="button"
            role="radio"
            aria-checked={selected}
            className={[
              "rounded-lg border px-3 py-2 text-left transition-colors",
              selected
                ? "border-accent-strong bg-[var(--cd-color-accent-soft)]"
                : "border-line hover:bg-[var(--cd-color-nav-bg)]",
            ].join(" ")}
            onClick={() => setView(option)}
          >
            <span className="block text-[12px] font-medium text-ink">
              {t(`transcript.view.${option}`)}
            </span>
            <span className="mt-0.5 block text-[11px] leading-relaxed text-ink-subtle">
              {t(`transcript.view.${option}.desc`)}
            </span>
          </button>
        );
      })}
    </div>
  );
}
