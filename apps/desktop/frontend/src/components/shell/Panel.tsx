import type { ReactNode } from "react";

export function Panel({
  title,
  children,
}: {
  title: string;
  children?: ReactNode;
}) {
  return (
    <aside
      data-testid="side-panel"
      className="my-2 w-[260px] shrink-0 overflow-hidden rounded-l-[var(--cd-radius-xl)] border border-r-0 border-[var(--cd-panel-border)] bg-[var(--cd-panel-bg)]"
    >
      <div className="flex h-11 items-center px-4 text-[12px] font-medium tracking-wide text-ink-subtle">
        {title}
      </div>
      <div className="px-2">{children}</div>
    </aside>
  );
}
