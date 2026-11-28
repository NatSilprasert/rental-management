"use client";

import { UserCogIcon } from "lucide-react";
import {
  DropdownMenuRadioGroup,
  DropdownMenuRadioItem,
  DropdownMenuSub,
  DropdownMenuSubContent,
  DropdownMenuSubTrigger,
} from "@/components/ui/dropdown-menu";
import { OptionLabel } from "@/components/ui/option-label";
import { useWorkspace } from "@/features/workspace/WorkspaceProvider";
import type { Role } from "@/lib/api/generated/model";
import { assignableRoles, roleOptions } from "@/lib/roles";

type AssignableRole = Exclude<Role, "owner">;

/** "Change role" row-menu item that opens the roles you're allowed to assign. */
export function RoleSubMenu({
  value,
  disabled,
  onChange,
}: {
  value: Role;
  disabled?: boolean;
  onChange: (role: AssignableRole) => void;
}) {
  const { workspace } = useWorkspace();

  return (
    <DropdownMenuSub>
      <DropdownMenuSubTrigger disabled={disabled}>
        <UserCogIcon />
        Change role
      </DropdownMenuSubTrigger>
      <DropdownMenuSubContent>
        <DropdownMenuRadioGroup value={value} onValueChange={(role) => role !== value && onChange(role)}>
          {roleOptions(assignableRoles(workspace.role)).map((o) => (
            <DropdownMenuRadioItem key={o.value} value={o.value} closeOnClick>
              <OptionLabel label={o.label} description={o.description} />
            </DropdownMenuRadioItem>
          ))}
        </DropdownMenuRadioGroup>
      </DropdownMenuSubContent>
    </DropdownMenuSub>
  );
}
