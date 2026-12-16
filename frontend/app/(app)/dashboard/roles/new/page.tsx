import { redirect } from "next/navigation";

import { AccessDenied } from "@/components/access-denied";
import { RoleForm } from "@/components/role-form";
import { hasPermission, PERMISSIONS } from "@/lib/permissions";
import { getCurrentUser } from "@/lib/session";

export default async function NewRolePage() {
  const user = await getCurrentUser();
  if (!user) {
    redirect("/");
  }

  if (!hasPermission(user, PERMISSIONS.ROLES_CREATE)) {
    return (
      <AccessDenied
        title="New role"
        description="You need the roles.create permission to create roles. Ask an administrator to grant it to your role."
      />
    );
  }

  return <RoleForm mode="create" />;
}
