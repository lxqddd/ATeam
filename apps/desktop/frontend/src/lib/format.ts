import type { Locale } from "./i18n";

export function formatRelativeTime(
  value: string,
  locale: Locale,
  t: (key: string, params?: Record<string, string | number>) => string,
): string {
  const time = Date.parse(value);
  if (Number.isNaN(time)) return "";
  const minutes = Math.max(0, Math.round((Date.now() - time) / 60000));
  if (minutes < 1) return t("panel.justNow");
  if (minutes < 60) return t("panel.minutes", { count: minutes });
  const hours = Math.round(minutes / 60);
  if (hours < 24) return t("panel.hours", { count: hours });
  const days = Math.round(hours / 24);
  if (days < 7) return t("panel.days", { count: days });
  return new Intl.DateTimeFormat(locale, {
    year: "numeric",
    month: "short",
    day: "numeric",
  }).format(time);
}

export function formatDateTime(value: string, locale: Locale): string {
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return "";
  return new Intl.DateTimeFormat(locale, {
    dateStyle: "medium",
    timeStyle: "short",
  }).format(date);
}

export function formatCompactNumber(value: number, locale: Locale): string {
  const format = (scaled: number) =>
    new Intl.NumberFormat(locale, { maximumFractionDigits: 1 }).format(scaled);
  if (value >= 1_000_000) return `${format(value / 1_000_000)}M`;
  if (value >= 1_000) return `${format(value / 1_000)}k`;
  return new Intl.NumberFormat(locale).format(value);
}

export function formatCost(value: number, locale: Locale): string {
  const format = (minimum: number) =>
    new Intl.NumberFormat(locale, {
      style: "currency",
      currency: "USD",
      minimumFractionDigits: minimum,
      maximumFractionDigits: minimum,
    }).format(value);
  if (value <= 0) return format(0);
  if (value < 0.01) return format(4);
  return format(2);
}

export function formatNumber(value: number, locale: Locale): string {
  return new Intl.NumberFormat(locale).format(value);
}
