import { useCallback } from "react";
import {
  isLocale,
  storedLocale,
  translate,
  type Locale,
  type TranslationParams,
} from "./i18n";
import { useSettingsStore } from "../stores/settings";

export function useI18n() {
  const configured = useSettingsStore((state) => state.settings?.locale);
  const locale: Locale = isLocale(configured) ? configured : storedLocale();
  const t = useCallback(
    (key: string, params?: TranslationParams) =>
      translate(locale, key, params),
    [locale],
  );
  return { locale, t };
}
