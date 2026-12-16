import { redirect } from "next/navigation";

import { AccessDenied } from "@/components/access-denied";
import { UserForm } from "@/components/user-form";
import { hasPermission, PERMISSIONS } from "@/lib/permissions";
import { getCurrentUser } from "@/lib/session";

export default async function EditUserPage({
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
    !hasPermission(user, PERMISSIONS.USERS_VIEW) ||
    !hasPermission(user, PERMISSIONS.USERS_UPDATE)
  ) {
    return (
      <AccessDenied
        title="Edit user"
        description="You need the users.view and users.update permissions to edit users. Ask an administrator to grant them to your role."
      />
    );
  }

  return (
    <UserForm
      mode="edit"
      userId={id}
      currentUserId={user.id}
      isAdmin={user.role.slug === "admin"}
      actorPermissions={user.permissions}
    />
  );
}
