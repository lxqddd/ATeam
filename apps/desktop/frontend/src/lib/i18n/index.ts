import { enUS } from "./en-US";
import { zhCN } from "./zh-CN";
import {
  interpolate,
  isLocale,
  type Locale,
  type TranslationParams,
} from "./types";

const dictionaries: Record<Locale, Record<string, string>> = {
  "zh-CN": zhCN,
  "en-US": enUS,
};

const STORAGE_KEY = "ateam.locale";

export function storedLocale(): Locale {
  if (typeof localStorage === "undefined") return "zh-CN";
  const value = localStorage.getItem(STORAGE_KEY);
  return isLocale(value) ? value : "zh-CN";
}

export function storeLocale(locale: Locale) {
  localStorage.setItem(STORAGE_KEY, locale);
}

export function translate(
  locale: Locale,
  key: string,
  params?: TranslationParams,
): string {
  const value =
    dictionaries[locale][key] ??
    dictionaries["zh-CN"][key] ??
    key;
  return interpolate(value, params);
}

// translateCode resolves a backend-provided code (a message error or route
// reason) through the dictionary for the active locale. Unknown codes and
// text persisted before codes existed are returned unchanged, so old rows
// keep rendering their original text.
export function translateCode(
  locale: Locale,
  prefix: string,
  value: string,
): string {
  const key = `${prefix}.${value}`;
  if (key in dictionaries["zh-CN"]) {
    return translate(locale, key);
  }
  return value;
}

export { isLocale, type Locale, type TranslationParams };
