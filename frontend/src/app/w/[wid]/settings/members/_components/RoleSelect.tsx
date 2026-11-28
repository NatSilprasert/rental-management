"use client";

import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import type { Role } from "@/lib/api/generated/model";
import { ROLE_DESCRIPTION, ROLE_LABEL } from "@/lib/roles";

type AssignableRole = Exclude<Role, "owner">;

export function RoleSelect({
  value,
  options,
  onChange,
  disabled,
  className,
  size,
}: {
  value: AssignableRole;
  options: AssignableRole[];
  onChange: (role: AssignableRole) => void;
  disabled?: boolean;
  className?: string;
  size?: "sm" | "default";
}) {
  return (
    <Select
      items={options.map((r) => ({ value: r, label: ROLE_LABEL[r] }))}
      value={value}
      onValueChange={(v) => v && onChange(v as AssignableRole)}
      disabled={disabled}
    >
      <SelectTrigger className={className} size={size} aria-label="Role">
        <SelectValue />
      </SelectTrigger>
      <SelectContent className="min-w-64">
        {options.map((r) => (
          <SelectItem key={r} value={r}>
            <span className="flex flex-col">
              <span>{ROLE_LABEL[r]}</span>
              <span className="text-xs text-muted-foreground">{ROLE_DESCRIPTION[r]}</span>
            </span>
          </SelectItem>
        ))}
      </SelectContent>
    </Select>
  );
}
