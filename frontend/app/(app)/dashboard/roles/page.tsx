import { redirect } from "next/navigation";

import { AccessDenied } from "@/components/access-denied";
import { RolesManager } from "@/components/roles-manager";
import { hasPermission, PERMISSIONS } from "@/lib/permissions";
import { getCurrentUser } from "@/lib/session";

export default async function RolesPage() {
  const user = await getCurrentUser();
  if (!user) {
    redirect("/");
  }

  if (!hasPermission(user, PERMISSIONS.ROLES_VIEW)) {
    return (
      <AccessDenied
        title="Role management"
        description="You need the roles.view permission to view and manage roles. Ask an administrator to grant it to your role."
      />
    );
  }

  return (
    <RolesManager
      canCreate={hasPermission(user, PERMISSIONS.ROLES_CREATE)}
      canUpdate={hasPermission(user, PERMISSIONS.ROLES_UPDATE)}
      canDelete={hasPermission(user, PERMISSIONS.ROLES_DELETE)}
    />
  );
}
