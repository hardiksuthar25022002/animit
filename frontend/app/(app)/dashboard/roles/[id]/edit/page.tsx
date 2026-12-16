import { redirect } from "next/navigation";

import { AccessDenied } from "@/components/access-denied";
import { RoleForm } from "@/components/role-form";
import { hasPermission, PERMISSIONS } from "@/lib/permissions";
import { getCurrentUser } from "@/lib/session";

export default async function EditRolePage({
  params,
}: {
  params: Promise<{ id: string }>;
}) {
  const user = await getCurrentUser();
  if (!user) {
    redirect("/");
  }

  const { id } = await params;

  if (
    !hasPermission(user, PERMISSIONS.ROLES_VIEW) ||
    !hasPermission(user, PERMISSIONS.ROLES_UPDATE)
  ) {
    return (
      <AccessDenied
        title="Edit role"
        description="You need the roles.view and roles.update permissions to edit roles. Ask an administrator to grant them to your role."
      />
    );
  }

  return <RoleForm mode="edit" roleId={id} />;
}
