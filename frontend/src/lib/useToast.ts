import { useMemo } from "react";
import { toast } from "sonner";
import { useI18n } from "@/i18n/I18nProvider";

/** Toasts with a heading that says how it went and the message under it.
 *  Use this instead of calling sonner's `toast` directly. */
export function useToast() {
  const { t } = useI18n();

  return useMemo(() => {
    const show = (kind: "success" | "error" | "warning") => (message: string) =>
      toast[kind](t.toast[kind], { description: message });
    return { success: show("success"), error: show("error"), warning: show("warning") };
  }, [t]);
}
