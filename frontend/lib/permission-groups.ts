import type { Permission } from "@/lib/api";

const GROUP_LABELS: Record<string, string> = {
  users: "Users",
  roles: "Roles",
};

const GROUP_ORDER = ["users", "roles"];

function capitalize(value: string) {
  return value.charAt(0).toUpperCase() + value.slice(1);
}

export function permissionLabel(code: string) {
  const [group = "", action = code] = code.split(".");
  return `${GROUP_LABELS[group] ?? capitalize(group)} · ${capitalize(action)}`;
}

export function groupPermissions(permissions: Permission[]) {
  const groups = new Map<string, Permission[]>();
  for (const permission of permissions) {
    const group = permission.code.split(".")[0] ?? "other";
    const list = groups.get(group) ?? [];
    list.push(permission);
    groups.set(group, list);
  }
  return Array.from(groups.entries())
    .sort(([a], [b]) => {
      const ai = GROUP_ORDER.indexOf(a);
      const bi = GROUP_ORDER.indexOf(b);
      return (ai === -1 ? 99 : ai) - (bi === -1 ? 99 : bi) || a.localeCompare(b);
    })
    .map(([key, items]) => ({
      key,
      label: GROUP_LABELS[key] ?? capitalize(key),
      items,
    }));
}
