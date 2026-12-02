import { Component, type ErrorInfo, type ReactNode } from "react";
import { storedLocale, translate } from "../lib/i18n";

type Props = { children: ReactNode };
type State = { error: Error | null };

export class ErrorBoundary extends Component<Props, State> {
  state: State = { error: null };

  static getDerivedStateFromError(error: Error): State {
    return { error };
  }

  componentDidCatch(error: Error, info: ErrorInfo) {
    console.error("render error:", error, info.componentStack);
  }

  render() {
    const { error } = this.state;
    if (!error) return this.props.children;

    const locale = storedLocale();
    return (
      <div
        role="alert"
        className="grid h-dvh place-items-center bg-canvas-subtle p-6 text-center"
      >
        <div className="max-w-md space-y-3">
          <h1 className="text-[15px] font-semibold text-ink">
            {translate(locale, "errorBoundary.title")}
          </h1>
          <p className="break-words text-[12px] text-ink-muted">
            {translate(locale, "errorBoundary.body", {
              message: error.message,
            })}
          </p>
          <button
            type="button"
            className="rounded-md bg-accent px-3 py-1.5 text-[12px] text-[var(--cd-color-text-on-accent)]"
            onClick={() => window.location.reload()}
          >
            {translate(locale, "errorBoundary.reload")}
          </button>
        </div>
      </div>
    );
  }
}
