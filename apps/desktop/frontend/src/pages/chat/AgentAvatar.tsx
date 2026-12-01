export function AgentAvatar({
  name,
  avatarPath,
  size = 28,
}: {
  name: string;
  avatarPath?: string;
  size?: number;
}) {
  if (avatarPath) {
    return (
      <img
        src={avatarPath}
        alt=""
        style={{ width: size, height: size }}
        className="shrink-0 rounded-full object-cover"
      />
    );
  }
  return (
    <span
      style={{ width: size, height: size }}
      className="grid shrink-0 place-items-center rounded-full bg-[var(--cd-color-accent-soft)] text-[11px] font-semibold text-accent-strong"
    >
      {name.slice(0, 1).toUpperCase() || "A"}
    </span>
  );
}
