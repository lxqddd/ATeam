import type { ReactNode } from "react";

export function Workspace({
  children,
  joined,
}: {
  children: ReactNode;
  joined: boolean;
}) {
  return (
    <main
      className={[
        "my-2 mr-2 min-w-0 flex-1 overflow-hidden border border-[var(--cd-panel-border)] bg-[var(--cd-workspace-bg)] shadow-[var(--cd-shadow-sm)]",
        joined
          ? "ml-0 rounded-r-[var(--cd-radius-xl)]"
          : "ml-2 rounded-[var(--cd-radius-xl)]",
      ].join(" ")}
    >
      {children}
    </main>
  );
}
