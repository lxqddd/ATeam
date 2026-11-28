import { APP_NAME } from "@ateam/shared";
import { ThemeSwitcher } from "./components/ThemeSwitcher";

export default function App() {
  return (
    <div className="min-h-full bg-canvas-subtle p-8 text-ink">
      <div className="mx-auto max-w-3xl">
        <h1 className="text-2xl font-semibold">{APP_NAME}</h1>
        <p className="mt-1 text-sm text-ink-muted">
          Local-first multi-agent collaboration workspace
        </p>

        <section className="mt-8">
          <h2 className="text-sm font-medium text-ink-muted">外观</h2>
          <ThemeSwitcher />
        </section>

        <section className="mt-8 rounded-xl border border-line bg-surface p-4 shadow-[var(--cd-shadow-sm)]">
          <div className="text-sm font-medium">主题预览</div>
          <p className="mt-1 text-sm text-ink-muted">
            面板、文字、边框与强调色都会随主题切换。
          </p>
          <button
            type="button"
            className="mt-3 rounded-md bg-accent px-3 py-1.5 text-sm text-[var(--cd-color-text-on-accent)]"
          >
            主操作
          </button>
        </section>
      </div>
    </div>
  );
}
