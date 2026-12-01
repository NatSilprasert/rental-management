"use client"

import type { CSSProperties } from "react"
import { Toaster as Sonner, type ToasterProps } from "sonner"
import { CheckIcon, Loader2Icon, XIcon } from "lucide-react"
import { useI18n } from "@/i18n/I18nProvider"
import { cn } from "@/lib/utils"
import "./toast.css"

const Toaster = ({ className, ...props }: ToasterProps) => {
  const { t } = useI18n()

  return (
    <Sonner
      className={cn("toaster", className)}
      closeButton
      icons={{
        success: <CheckIcon />,
        error: <XIcon />,
        warning: <span aria-hidden>!</span>,
        info: <span aria-hidden>i</span>,
        loading: <Loader2Icon className="animate-spin" />,
        close: <XIcon />,
      }}
      style={{ "--width": "320px" } as CSSProperties}
      toastOptions={{
        unstyled: true,
        closeButtonAriaLabel: t.common.close,
        classNames: { toast: "app-toast" },
      }}
      {...props}
    />
  )
}

export { Toaster }
