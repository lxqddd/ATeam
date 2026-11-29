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

export { isLocale, type Locale, type TranslationParams };
