import type { CSSProperties } from "react";
import { PanelLeftClose, PanelLeftOpen } from "lucide-react";
import { useUiStore } from "../../stores/ui";

const drag = { "--wails-draggable": "drag" } as CSSProperties;
const noDrag = { "--wails-draggable": "no-drag" } as CSSProperties;

export function TitleBar({ title }: { title: string }) {
  const collapsed = useUiStore((s) => s.panelCollapsed);
  const toggle = useUiStore((s) => s.togglePanel);

  return (
    <header className="flex h-11 shrink-0 items-center gap-2 px-3" style={drag}>
      <button
        type="button"
        aria-label={collapsed ? "展开侧栏" : "收起侧栏"}
        className="grid size-7 place-items-center rounded-md text-ink-muted hover:bg-[var(--cd-color-nav-bg)]"
        style={noDrag}
        onClick={toggle}
      >
        {collapsed ? <PanelLeftOpen size={16} /> : <PanelLeftClose size={16} />}
      </button>
      <span className="text-[13px] font-medium text-ink">{title}</span>
    </header>
  );
}
