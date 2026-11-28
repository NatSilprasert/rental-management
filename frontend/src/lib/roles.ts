import type { Permission, Role } from "@/lib/api/generated/model";

// Mirrors backend/internal/workspace/perm.go. The backend is the authority;
// this only decides which controls to show.
export const ROLE_RANK: Record<Role, number> = { owner: 5, admin: 4, manager: 3, staff: 2, viewer: 1 };

export const ROLE_LABEL: Record<Role, string> = {
  owner: "Owner",
  admin: "Admin",
  manager: "Manager",
  staff: "Staff",
  viewer: "Viewer",
};

export const ROLE_DESCRIPTION: Record<Exclude<Role, "owner">, string> = {
  admin: "Everything except deleting the workspace",
  manager: "Manage properties, rooms and the chatbot",
  staff: "Update room availability, read chats",
  viewer: "Read-only access",
};

export const outranks = (actor: Role, target: Role) => ROLE_RANK[actor] > ROLE_RANK[target];

/** Roles the actor may assign or invite as (never owner). */
export const assignableRoles = (actor: Role): Exclude<Role, "owner">[] =>
  (["admin", "manager", "staff", "viewer"] as const).filter((r) => outranks(actor, r));

export const can = (permissions: Permission[] | undefined, p: Permission) => !!permissions?.includes(p);

/** Roles as dropdown options. */
export const roleOptions = (roles: Exclude<Role, "owner">[]) =>
  roles.map((value) => ({ value, label: ROLE_LABEL[value], description: ROLE_DESCRIPTION[value] }));
