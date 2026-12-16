import { redirect } from "next/navigation";

import { AccessDenied } from "@/components/access-denied";
import { UserForm } from "@/components/user-form";
import { hasPermission, PERMISSIONS } from "@/lib/permissions";
import { getCurrentUser } from "@/lib/session";

export default async function NewUserPage() {
  const user = await getCurrentUser();
  if (!user) {
    redirect("/");
  }

  if (!hasPermission(user, PERMISSIONS.USERS_CREATE)) {
    return (
      <AccessDenied
        title="Add user"
        description="You need the users.create permission to create users. Ask an administrator to grant it to your role."
      />
    );
  }

  return (
    <UserForm
      mode="create"
      currentUserId={user.id}
      isAdmin={user.role.slug === "admin"}
      actorPermissions={user.permissions}
    />
  );
}
