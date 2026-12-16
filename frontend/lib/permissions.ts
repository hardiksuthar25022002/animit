import type { User } from "@/lib/api";

export const PERMISSIONS = {
  USERS_VIEW: "users.view",
  USERS_CREATE: "users.create",
  USERS_UPDATE: "users.update",
  USERS_DELETE: "users.delete",
  ROLES_VIEW: "roles.view",
  ROLES_CREATE: "roles.create",
  ROLES_UPDATE: "roles.update",
  ROLES_DELETE: "roles.delete",
} as const;

/** Administrators implicitly have every permission (mirrors the API). */
export function hasPermission(
  user: Pick<User, "role" | "permissions">,
  code: string,
): boolean {
  return user.role.slug === "admin" || user.permissions.includes(code);
}
