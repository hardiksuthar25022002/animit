import { redirect } from "next/navigation";

import { AccessDenied } from "@/components/access-denied";
import { UsersManager } from "@/components/users-manager";
import { hasPermission, PERMISSIONS } from "@/lib/permissions";
import { getCurrentUser } from "@/lib/session";

export default async function UsersPage() {
  const user = await getCurrentUser();
  if (!user) {
    redirect("/");
  }

  if (!hasPermission(user, PERMISSIONS.USERS_VIEW)) {
    return (
      <AccessDenied
        title="User management"
        description="You need the users.view permission to view and manage users. Ask an administrator to grant it to your role."
      />
    );
  }

  return (
    <UsersManager
      currentUserId={user.id}
      canCreate={hasPermission(user, PERMISSIONS.USERS_CREATE)}
      canUpdate={hasPermission(user, PERMISSIONS.USERS_UPDATE)}
      canDelete={hasPermission(user, PERMISSIONS.USERS_DELETE)}
      isAdmin={user.role.slug === "admin"}
      actorPermissions={user.permissions}
    />
  );
}
