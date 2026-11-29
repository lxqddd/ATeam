import {
  isValidElement,
  useState,
  type ReactNode,
} from "react";
import ReactMarkdown from "react-markdown";
import rehypeHighlight from "rehype-highlight";
import remarkGfm from "remark-gfm";
import { Check, Copy } from "lucide-react";
import { useI18n } from "../../lib/useI18n";

function textOf(node: ReactNode): string {
  if (typeof node === "string" || typeof node === "number") {
    return String(node);
  }
  if (Array.isArray(node)) {
    return node.map(textOf).join("");
  }
  if (isValidElement<{ children?: ReactNode }>(node)) {
    return textOf(node.props.children);
  }
  return "";
}

async function copyText(text: string): Promise<boolean> {
  try {
    await navigator.clipboard.writeText(text);
    return true;
  } catch {
    try {
      const area = document.createElement("textarea");
      area.value = text;
      area.style.position = "fixed";
      area.style.opacity = "0";
      document.body.appendChild(area);
      area.select();
      const copied = document.execCommand("copy");
      document.body.removeChild(area);
      return copied;
    } catch {
      return false;
    }
  }
}

function CodeBlock({ children }: { children?: ReactNode }) {
  const { t } = useI18n();
  const [copied, setCopied] = useState(false);
  const code = textOf(children).replace(/\n$/, "");

  async function copy() {
    if (await copyText(code)) {
      setCopied(true);
      window.setTimeout(() => setCopied(false), 1500);
    }
  }

  return (
    <div className="group relative my-2">
      <pre className="overflow-x-auto rounded-lg bg-[var(--cd-chat-markdown-bg)] p-3 font-mono text-[12px] leading-relaxed">
        {children}
      </pre>
      <button
        type="button"
        aria-label={t("markdown.copyCode")}
        title={t("markdown.copyCode")}
        className="absolute right-2 top-2 rounded-md border border-line bg-[var(--cd-chat-popover-bg)] p-1.5 text-ink-subtle opacity-0 transition-opacity hover:text-ink group-hover:opacity-100 focus-visible:opacity-100"
        onClick={() => void copy()}
      >
        {copied ? <Check size={12} /> : <Copy size={12} />}
      </button>
    </div>
  );
}

export function Markdown({ content }: { content: string }) {
  return (
    <div className="markdown text-[13px] leading-relaxed text-ink">
      <ReactMarkdown
        remarkPlugins={[remarkGfm]}
        rehypePlugins={[rehypeHighlight]}
        components={{ pre: CodeBlock }}
      >
        {content}
      </ReactMarkdown>
    </div>
  );
}

function isLongContent(content: string): boolean {
  return content.length > 2400 || content.split("\n").length > 40;
}

export function Collapsible({
  content,
  children,
}: {
  content: string;
  children: ReactNode;
}) {
  const { t } = useI18n();
  const [expanded, setExpanded] = useState(false);
  const long = isLongContent(content);
  if (!long) return <>{children}</>;
  return (
    <div>
      <div
        className={
          expanded
            ? "relative"
            : "relative max-h-80 overflow-hidden"
        }
      >
        {children}
        {!expanded && (
          <div className="pointer-events-none absolute inset-x-0 bottom-0 h-16 bg-gradient-to-t from-[var(--cd-chat-tool-detail-bg)] to-transparent" />
        )}
      </div>
      <button
        type="button"
        className="mt-1 text-[11px] text-accent-strong hover:underline"
        onClick={() => setExpanded((current) => !current)}
      >
        {expanded ? t("markdown.collapse") : t("markdown.expand")}
      </button>
    </div>
  );
}

export function ThinkingBlock({
  content,
  live,
}: {
  content: string;
  live?: string;
}) {
  const { t } = useI18n();
  const text = [content, live ?? ""].filter(Boolean).join("");
  if (!text.trim()) return null;
  return (
    <details className="group mb-2 rounded-lg border border-line-subtle bg-[var(--cd-chat-tool-detail-bg)] px-2.5 py-1.5 text-[12px]">
      <summary className="cursor-pointer list-none text-[11px] text-ink-subtle">
        {live ? t("markdown.thinkingLive") : t("markdown.thinking")}
      </summary>
      <div className="mt-2 max-h-60 overflow-y-auto whitespace-pre-wrap break-words font-mono text-[11px] leading-relaxed text-ink-muted">
        {text}
      </div>
    </details>
  );
}

export function CopyButton({ text, label }: { text: string; label?: string }) {
  const { t } = useI18n();
  const copyLabel = label ?? t("markdown.copy");
  const [copied, setCopied] = useState(false);
  return (
    <button
      type="button"
      aria-label={copyLabel}
      className="flex items-center gap-1 hover:text-ink"
      onClick={() => {
        void copyText(text).then((ok) => {
          if (!ok) return;
          setCopied(true);
          window.setTimeout(() => setCopied(false), 1500);
        });
      }}
    >
      {copied ? <Check size={12} /> : <Copy size={12} />}
      {copied ? t("markdown.copied") : copyLabel}
    </button>
  );
}
