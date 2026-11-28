import { Bot, MessagesSquare, Plug, Settings } from "lucide-react";
import { NavLink } from "react-router-dom";

const items = [
  { to: "/agents", label: "Agents", icon: Bot },
  { to: "/chat", label: "Chat", icon: MessagesSquare },
  { to: "/models", label: "Models", icon: Plug },
  { to: "/settings", label: "Settings", icon: Settings },
];

export function Rail() {
  return (
    <nav className="flex w-[52px] shrink-0 flex-col items-center gap-1 py-2">
      {items.map(({ to, label, icon: Icon }) => (
        <NavLink
          key={to}
          to={to}
          aria-label={label}
          title={label}
          className={({ isActive }) =>
            [
              "grid size-9 place-items-center rounded-[10px]",
              isActive
                ? "bg-[var(--cd-color-nav-bg)] text-ink"
                : "text-ink-muted hover:bg-[var(--cd-color-nav-bg)]",
            ].join(" ")
          }
        >
          <Icon size={18} />
        </NavLink>
      ))}
    </nav>
  );
}
