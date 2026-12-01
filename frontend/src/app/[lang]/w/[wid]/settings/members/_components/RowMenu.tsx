"use client";

import { CopyIcon, EllipsisIcon } from "lucide-react";
import { Button } from "@/components/ui/button";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import { useI18n } from "@/i18n/I18nProvider";
import { useToast } from "@/lib/useToast";

/** The "⋯" menu at the end of a row. Every row can copy its email; pass the rest as children. */
export function RowMenu({ name, email, children }: { name: string; email: string; children?: React.ReactNode }) {
  const { t } = useI18n();
  const toast = useToast();
  const copyEmail = async () => {
    try {
      await navigator.clipboard.writeText(email);
      toast.success(t.members.emailCopied);
    } catch {
      toast.error(t.members.emailCopyFailed);
    }
  };

  return (
    <DropdownMenu>
      <DropdownMenuTrigger
        render={
          <Button variant="ghost" size="icon-sm" className="text-muted-foreground" aria-label={t.members.actionsFor(name)} />
        }
      >
        <EllipsisIcon className="size-4.5" />
      </DropdownMenuTrigger>
      <DropdownMenuContent align="end">
        <DropdownMenuItem onClick={copyEmail}>
          <CopyIcon />
          {t.members.copyEmail}
        </DropdownMenuItem>
        {children}
      </DropdownMenuContent>
    </DropdownMenu>
  );
}
