import { Bot, MessagesSquare, Plug, Settings } from "lucide-react";
import { NavLink } from "react-router-dom";
import { useI18n } from "../../lib/useI18n";

const items = [
  { to: "/agents", key: "nav.agents", icon: Bot },
  { to: "/chat", key: "nav.chat", icon: MessagesSquare },
  { to: "/models", key: "nav.models", icon: Plug },
  { to: "/settings", key: "nav.settings", icon: Settings },
];

export function Rail() {
  const { t } = useI18n();
  return (
    <nav className="flex w-[52px] shrink-0 flex-col items-center gap-1 py-2">
      {items.map(({ to, key, icon: Icon }) => (
        <NavLink
          key={to}
          to={to}
          aria-label={t(key)}
          title={t(key)}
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
