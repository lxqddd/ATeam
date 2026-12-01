import { useMemo, useRef, useState } from "react";
import { Link } from "react-router-dom";
import { AtSign, Send, X } from "lucide-react";
import { useI18n } from "../../lib/useI18n";
import { AgentAvatar } from "./AgentAvatar";
import type { Member } from "./types";

export function MessageComposer({
  members,
  streaming,
  needsLeadModel,
  onSend,
}: {
  members: Member[];
  streaming: boolean;
  needsLeadModel: boolean;
  onSend: (text: string, mentionIDs: string[]) => Promise<void>;
}) {
  const { t } = useI18n();
  const [draft, setDraft] = useState("");
  const [mentions, setMentions] = useState<Member[]>([]);
  const [mentionQuery, setMentionQuery] = useState<string | null>(null);
  const [sending, setSending] = useState(false);
  const inputRef = useRef<HTMLTextAreaElement>(null);

  const mentionMatches = useMemo(() => {
    if (mentionQuery === null) return [];
    const query = mentionQuery.trim().toLowerCase();
    return members.filter(
      (member) =>
        !mentions.some((selected) => selected.id === member.id) &&
        (query === "" || member.name.toLowerCase().includes(query)),
    );
  }, [mentionQuery, members, mentions]);

  function handleDraftChange(value: string) {
    setDraft(value);
    const match = /(^|\s)@([^\s@]*)$/.exec(value);
    if (match && members.length > 0) {
      setMentionQuery(match[2]);
    } else {
      setMentionQuery(null);
    }
  }

  function selectMention(member: Member) {
    const index = draft.lastIndexOf("@");
    const trimmed =
      index >= 0 ? draft.slice(0, index).trimEnd() : draft.trimEnd();
    setDraft(trimmed ? `${trimmed} ` : "");
    setMentions((previous) =>
      previous.some((selected) => selected.id === member.id)
        ? previous
        : [...previous, member],
    );
    setMentionQuery(null);
    inputRef.current?.focus();
  }

  function removeMention(memberID: string) {
    setMentions((previous) =>
      previous.filter((member) => member.id !== memberID),
    );
  }

  async function submit() {
    const text = draft.trim();
    if (!text || sending || needsLeadModel) return;
    setSending(true);
    try {
      await onSend(
        text,
        mentions.map((member) => member.id),
      );
      setDraft("");
      setMentions([]);
      setMentionQuery(null);
    } catch {
      // The parent surfaces send failures; keep the draft for another try.
    } finally {
      setSending(false);
    }
  }

  if (needsLeadModel) {
    return (
      <div className="rounded-lg border border-[var(--cd-color-warning-border)] bg-[var(--cd-color-warning-soft)] px-3 py-2 text-[12px] text-[var(--cd-color-warning)]">
        {t("chat.leadGuard")}
        <Link to="/settings" className="ml-1 underline">
          {t("chat.leadGuard.link")}
        </Link>
      </div>
    );
  }

  return (
    <div className="relative">
      {mentionQuery !== null && mentionMatches.length > 0 && (
        <div
          role="listbox"
          aria-label={t("chat.mention.title")}
          className="absolute bottom-full left-0 mb-2 w-64 overflow-hidden rounded-lg border border-line bg-[var(--cd-chat-popover-bg)] shadow-[var(--cd-shadow-md)]"
        >
          {mentionMatches.map((member) => (
            <button
              key={member.id}
              type="button"
              role="option"
              aria-selected={false}
              className="flex w-full items-center gap-2 px-3 py-2 text-left text-[12px] text-ink hover:bg-[var(--cd-color-nav-bg)]"
              onClick={() => selectMention(member)}
            >
              <AgentAvatar
                name={member.name}
                avatarPath={member.avatarPath}
                size={20}
              />
              <span className="truncate">{member.name}</span>
              {member.role && (
                <span className="ml-auto text-[11px] text-ink-subtle">
                  {member.role}
                </span>
              )}
            </button>
          ))}
        </div>
      )}

      {mentions.length > 0 && (
        <div className="mb-1.5 flex flex-wrap gap-1">
          {mentions.map((member) => (
            <span
              key={member.id}
              className="inline-flex items-center gap-1 rounded-full bg-[var(--cd-color-accent-soft)] px-2 py-0.5 text-[11px] text-accent-strong"
            >
              @{member.name}
              <button
                type="button"
                aria-label={t("chat.mention.remove", { name: member.name })}
                onClick={() => removeMention(member.id)}
              >
                <X size={11} />
              </button>
            </span>
          ))}
        </div>
      )}

      <div className="flex items-end gap-2 rounded-lg border border-line bg-[var(--cd-chat-input-bg)] p-2">
        <button
          type="button"
          aria-label={t("chat.mention.button")}
          title={t("chat.mention.button")}
          disabled={members.length === 0}
          className="grid size-8 shrink-0 place-items-center rounded-md text-ink-subtle hover:bg-[var(--cd-color-nav-bg)] disabled:opacity-30"
          onClick={() => {
            const next = `${draft}${draft && !draft.endsWith(" ") ? " " : ""}@`;
            setDraft(next);
            setMentionQuery("");
            inputRef.current?.focus();
          }}
        >
          <AtSign size={15} />
        </button>
        <textarea
          ref={inputRef}
          className="max-h-40 min-h-9 flex-1 resize-none bg-transparent px-1 py-1.5 text-[13px] text-ink placeholder:text-ink-subtle"
          placeholder={
            members.length > 0
              ? t("chat.placeholder.mentions")
              : t("chat.placeholder.lead")
          }
          value={draft}
          onChange={(event) => handleDraftChange(event.target.value)}
          onKeyDown={(event) => {
            if (event.key === "Escape") {
              setMentionQuery(null);
              return;
            }
            if (
              (event.key === "Enter" || event.key === "Tab") &&
              !event.shiftKey &&
              mentionQuery !== null &&
              mentionMatches.length > 0
            ) {
              event.preventDefault();
              selectMention(mentionMatches[0]);
              return;
            }
            if (event.key === "Enter" && !event.shiftKey) {
              event.preventDefault();
              void submit();
            }
          }}
        />
        <button
          type="button"
          aria-label={t("chat.send")}
          disabled={!draft.trim() || sending}
          className="grid size-8 place-items-center rounded-md bg-accent text-[var(--cd-color-text-on-accent)] disabled:opacity-40"
          onClick={() => void submit()}
        >
          <Send size={15} />
        </button>
      </div>
      <div className="mt-1 px-1 text-[11px] text-ink-subtle">
        {streaming
          ? t("chat.hint.queue")
          : mentions.length > 0
            ? t("chat.hint.mentions", {
                names: mentions.map((member) => member.name).join(", "),
              })
            : t("chat.hint.lead")}
      </div>
    </div>
  );
}
