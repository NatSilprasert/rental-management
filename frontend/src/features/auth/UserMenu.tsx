"use client";

import { LogOutIcon } from "lucide-react";
import { Avatar, AvatarFallback, AvatarImage } from "@/components/ui/avatar";
import { Button } from "@/components/ui/button";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import { useI18n } from "@/i18n/I18nProvider";
import { useGetMe } from "@/lib/api/generated/auth/auth";
import { useSignOut } from "./useSignOut";

export function initials(nameOrEmail: string) {
  const parts = nameOrEmail
    .split(/[\s@.]+/)
    .map((part) => part.replace(/^[เ-ไ]+/, "")) // a Thai leading vowel isn't an initial
    .filter(Boolean);
  return (parts[0]?.[0] ?? "?").toUpperCase() + (parts[1]?.[0] ?? "").toUpperCase();
}

export function UserMenu() {
  const { t } = useI18n();
  const { data: me } = useGetMe();
  const signOut = useSignOut();

  if (!me) return <div className="size-(--control-sm) rounded-full bg-muted" />;

  return (
    <DropdownMenu>
      <DropdownMenuTrigger render={<Button variant="ghost" size="icon-sm" className="rounded-full" aria-label={t.auth.account} />}>
        <Avatar className="size-(--control-sm)">
          <AvatarImage src={me.avatarUrl || undefined} alt="" />
          <AvatarFallback>{initials(me.name || me.email)}</AvatarFallback>
        </Avatar>
      </DropdownMenuTrigger>
      <DropdownMenuContent align="end">
        <DropdownMenuGroup>
          <DropdownMenuLabel className="flex flex-col">
            <span className="text-sm text-foreground">{me.name}</span>
            <span className="text-xs font-medium break-all text-muted-foreground">{me.email}</span>
          </DropdownMenuLabel>
        </DropdownMenuGroup>
        <DropdownMenuSeparator />
        <DropdownMenuItem onClick={signOut}>
          <LogOutIcon />
          {t.auth.signOut}
        </DropdownMenuItem>
      </DropdownMenuContent>
    </DropdownMenu>
  );
}
