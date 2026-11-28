import { useI18n } from "@/i18n/I18nProvider";
import { ApiError } from "@/lib/api/fetcher";

/** Turns anything thrown by a request into text to show, in the current language. */
export function useErrorMessage() {
  const { t } = useI18n();

  return (error: unknown): string => {
    if (!(error instanceof ApiError)) return t.errors.generic;
    const message = t.errors.fromApi(error.message);
    if (!error.fields?.length) return message;
    return `${message}: ${error.fields.map((f) => f.field).join(", ")}`;
  };
}
