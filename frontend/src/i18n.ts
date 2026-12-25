import { ref } from "vue";
import english from "./locales/en.json";
import russian from "./locales/ru.json";

export type Locale = "ru" | "en";
export type TranslationKey = keyof typeof english;
const messages: Record<Locale, Record<string, string>> = {
  en: english,
  ru: russian,
};
const storageKey = "pressdesk.locale";

function readLocale(): Locale {
  if (typeof window === "undefined") return "en";
  try {
    return localStorage.getItem(storageKey) === "ru" ? "ru" : "en";
  } catch {
    return "en";
  }
}

export const locale = ref<Locale>(readLocale());
export const languageTag = () => (locale.value === "ru" ? "ru-RU" : "en-GB");

export function t(key: TranslationKey): string {
  return messages[locale.value][key] ?? english[key] ?? key;
}

export function setLocale(value: Locale) {
  if (value === locale.value) return;
  try {
    localStorage.setItem(storageKey, value);
  } catch {
    return;
  }
  // Rebuild labels initialized by components and service modules.
  window.location.reload();
}

if (typeof document !== "undefined") {
  document.documentElement.lang = locale.value;
  document.title = t("app.title");
}
