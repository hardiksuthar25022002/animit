"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { ArrowLeft, CircleAlert, LoaderCircle } from "lucide-react";

import { Alert, AlertDescription } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import { Checkbox } from "@/components/ui/checkbox";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import {
  ApiError,
  createUser,
  listPermissions,
  listRoles,
  listUsers,
  updateUser,
  type Permission,
  type Role,
  type User,
} from "@/lib/api";
import { groupPermissions } from "@/lib/permission-groups";

const EMAIL_PATTERN = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;

function errorMessage(error: unknown, fallback: string) {
  return error instanceof ApiError ? error.message : fallback;
}

function assignableRolesFor(
  roles: Role[],
  isAdmin: boolean,
  actorPermissions: string[],
) {
  return roles.filter(
    (role) =>
      isAdmin ||
      (role.slug !== "admin" &&
        !role.isSystem &&
        role.permissions.every((code) => actorPermissions.includes(code))),
  );
}

function canManageUser(
  target: User,
  isAdmin: boolean,
  actorPermissions: string[],
) {
  if (isAdmin) return true;
  if (target.role.slug === "admin") return false;
  return target.permissions.every((code) => actorPermissions.includes(code));
}

export function UserForm({
  mode,
  userId,
  currentUserId,
  isAdmin,
  actorPermissions,
}: {
  mode: "create" | "edit";
  userId?: string;
  currentUserId: string;
  isAdmin: boolean;
  actorPermissions: string[];
}) {
  const router = useRouter();
  const editing = mode === "edit";

  const [roles, setRoles] = useState<Role[]>([]);
  const [permissions, setPermissions] = useState<Permission[]>([]);
  const [loading, setLoading] = useState(true);
  const [loadError, setLoadError] = useState<string | null>(null);
  const [reloadKey, setReloadKey] = useState(0);

  const [name, setName] = useState("");
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [roleId, setRoleId] = useState("");
  const [isActive, setIsActive] = useState(true);
  const [mustChangePassword, setMustChangePassword] = useState(true);
  const [directPermissions, setDirectPermissions] = useState<string[]>([]);
  const [formError, setFormError] = useState<string | null>(null);
  const [saving, setSaving] = useState(false);

  useEffect(() => {
    let cancelled = false;

    async function load() {
      setLoading(true);
      setLoadError(null);
      try {
        const [nextRoles, nextUsers, nextPermissions] = await Promise.all([
          listRoles(),
          editing ? listUsers() : Promise.resolve([] as User[]),
          listPermissions(),
        ]);
        if (cancelled) return;

        setRoles(nextRoles);
        setPermissions(nextPermissions);

        if (editing) {
          const target = nextUsers.find((user) => user.id === userId);
          if (!target) {
            setLoadError("User not found. It may have been deleted.");
            return;
          }
          if (!canManageUser(target, isAdmin, actorPermissions)) {
            setLoadError("You do not have permission to edit this user.");
            return;
          }
          setName(target.name);
          setEmail(target.email);
          setPassword("");
          setRoleId(target.role.id);
          setIsActive(target.isActive);
          setMustChangePassword(Boolean(target.mustChangePassword));
          setDirectPermissions([...(target.directPermissions ?? [])]);
        } else {
          const assignable = assignableRolesFor(nextRoles, isAdmin, actorPermissions);
          const defaultRole =
            assignable.find((role) => role.slug === "member") ?? assignable[0];
          setName("");
          setEmail("");
          setPassword("");
          setRoleId(defaultRole?.id ?? "");
          setIsActive(true);
          setMustChangePassword(true);
          setDirectPermissions([]);
        }
      } catch (error) {
        if (!cancelled) {
          setLoadError(errorMessage(error, "Unable to load user details."));
        }
      } finally {
        if (!cancelled) setLoading(false);
      }
    }

    void load();
    return () => {
      cancelled = true;
    };
  }, [editing, userId, isAdmin, actorPermissions, reloadKey]);

  const assignableRoles = assignableRolesFor(roles, isAdmin, actorPermissions);
  const roleItems = assignableRoles.map((role) => ({ label: role.name, value: role.id }));
  const grantablePermissions = isAdmin
    ? permissions
    : permissions.filter((permission) =>
        actorPermissions.includes(permission.code),
      );
  const permissionGroups = groupPermissions(grantablePermissions);

  function toggleDirectPermission(code: string, checked: boolean) {
    setDirectPermissions((current) =>
      checked
        ? current.includes(code)
          ? current
          : [...current, code]
        : current.filter((item) => item !== code),
    );
  }

  async function handleSubmit(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (saving) return;

    const trimmedName = name.trim();
    const normalizedEmail = email.trim().toLowerCase();
    if (!trimmedName) {
      setFormError("Full name is required.");
      return;
    }
    if (!EMAIL_PATTERN.test(normalizedEmail)) {
      setFormError("Enter a valid email address.");
      return;
    }
    if (!editing && password.length < 8) {
      setFormError("Password must be at least 8 characters.");
      return;
    }
    if (editing && password.length > 0 && password.length < 8) {
      setFormError("Password must be at least 8 characters.");
      return;
    }
    if (!roleId) {
      setFormError("Select a role for this user.");
      return;
    }

    setFormError(null);
    setSaving(true);
    try {
      if (editing && userId) {
        await updateUser(userId, {
          name: trimmedName,
          email: normalizedEmail,
          roleId,
          isActive,
          mustChangePassword,
          directPermissions,
          ...(password ? { password } : {}),
        });
      } else {
        await createUser({
          name: trimmedName,
          email: normalizedEmail,
          password,
          roleId,
          isActive,
          mustChangePassword: true,
          directPermissions,
        });
      }
      router.push("/dashboard/users");
      router.refresh();
    } catch (error) {
      setFormError(errorMessage(error, "Could not save the user. Please try again."));
      setSaving(false);
    }
  }

  return (
    <div className="grid gap-6">
      <div className="grid gap-3">
        <Button
          render={<Link href="/dashboard/users" />}
          nativeButton={false}
          variant="ghost"
          size="sm"
          className="-ml-2 w-fit"
        >
          <ArrowLeft aria-hidden="true" />
          Back to users
        </Button>
        <div>
          <h1 className="text-2xl font-semibold tracking-tight">
            {editing ? "Edit user" : "Invite user"}
          </h1>
          <p className="mt-1.5 text-sm text-muted-foreground">
            {editing
              ? "Update profile details, role or account status."
              : "Create an account and assign a role. The user will be asked to change the temporary password on first sign-in."}
          </p>
        </div>
      </div>

      <Card className="max-w-2xl">
        <CardHeader>
          <CardTitle>Account details</CardTitle>
          <CardDescription>
            {editing
              ? "Changes apply on the user's next request."
              : "Accounts are provisioned by administrators; there is no public sign-up."}
          </CardDescription>
        </CardHeader>
        <CardContent>
          {loading ? (
            <div className="flex items-center justify-center gap-2 py-10 text-sm text-muted-foreground">
              <LoaderCircle className="size-4 animate-spin" aria-hidden="true" />
              Loading user…
            </div>
          ) : loadError ? (
            <div className="grid gap-3">
              <Alert variant="destructive">
                <CircleAlert aria-hidden="true" />
                <AlertDescription>{loadError}</AlertDescription>
              </Alert>
              <div className="flex items-center gap-2">
                <Button
                  type="button"
                  variant="outline"
                  size="sm"
                  onClick={() => setReloadKey((key) => key + 1)}
                >
                  Try again
                </Button>
                <Button
                  render={<Link href="/dashboard/users" />}
                  nativeButton={false}
                  variant="ghost"
                  size="sm"
                >
                  Back to users
                </Button>
              </div>
            </div>
          ) : (
            <form onSubmit={handleSubmit} noValidate className="grid gap-4">
              {formError ? (
                <Alert variant="destructive">
                  <CircleAlert aria-hidden="true" />
                  <AlertDescription>{formError}</AlertDescription>
                </Alert>
              ) : null}

              {assignableRoles.length === 0 ? (
                <Alert>
                  <CircleAlert aria-hidden="true" />
                  <AlertDescription>
                    No assignable roles are available for your account. Ask an administrator to
                    grant you a role you can assign.
                  </AlertDescription>
                </Alert>
              ) : null}

              <div className="grid gap-4 sm:grid-cols-2">
                <div className="grid gap-2">
                  <Label htmlFor="user-name">Full name</Label>
                  <Input
                    id="user-name"
                    value={name}
                    onChange={(event) => setName(event.target.value)}
                    placeholder="Jane Doe"
                    autoComplete="off"
                    disabled={saving}
                    className="h-9"
                  />
                </div>

                <div className="grid gap-2">
                  <Label htmlFor="user-email">Email</Label>
                  <Input
                    id="user-email"
                    type="email"
                    value={email}
                    onChange={(event) => setEmail(event.target.value)}
                    placeholder="jane@example.com"
                    autoComplete="off"
                    disabled={saving}
                    className="h-9"
                  />
                </div>
              </div>

              <div className="grid gap-2">
                <Label htmlFor="user-password">
                  {editing ? "New password (optional)" : "Temporary password"}
                </Label>
                <Input
                  id="user-password"
                  type="password"
                  value={password}
                  onChange={(event) => setPassword(event.target.value)}
                  placeholder={
                    editing
                      ? "Leave blank to keep current password"
                      : "At least 8 characters"
                  }
                  autoComplete="new-password"
                  disabled={saving}
                  className="h-9"
                />
                <p className="text-xs text-muted-foreground">
                  {editing
                    ? "Setting a new password for another user requires them to change it on next sign-in."
                    : "Share this temporary password with the user. They must choose a new password when they first sign in."}
                </p>
              </div>

              <div className="grid gap-2">
                <Label htmlFor="user-role">Role</Label>
                <Select
                  items={roleItems}
                  value={roleId || null}
                  onValueChange={(value) =>
                    setRoleId(typeof value === "string" ? value : "")
                  }
                  disabled={saving || !isAdmin || assignableRoles.length === 0}
                >
                  <SelectTrigger id="user-role" className="h-9 w-full">
                    <SelectValue placeholder="Select a role" />
                  </SelectTrigger>
                  <SelectContent>
                    {assignableRoles.map((role) => (
                      <SelectItem key={role.id} value={role.id}>
                        {role.name}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
                {!isAdmin ? (
                  <p className="text-xs text-muted-foreground">
                    Only administrators can change a user&apos;s role.
                  </p>
                ) : null}
              </div>

              <div className="grid gap-3">
                <div>
                  <span className="text-sm font-medium">Direct permissions (optional)</span>
                  <p className="mt-1 text-xs text-muted-foreground">
                    Extra permissions granted directly to this user in addition to their role.
                  </p>
                </div>
                {permissionGroups.length > 0 ? (
                  permissionGroups.map((group) => (
                    <div key={group.key} className="grid gap-1.5">
                      <span className="text-xs font-medium tracking-wide text-muted-foreground uppercase">
                        {group.label}
                      </span>
                      <div className="grid gap-1.5 sm:grid-cols-2">
                        {group.items.map((permission) => (
                          <label
                            key={permission.code}
                            className="flex cursor-pointer items-start gap-2.5 rounded-lg border p-2.5 transition-colors hover:bg-muted/50"
                          >
                            <Checkbox
                              checked={directPermissions.includes(permission.code)}
                              onCheckedChange={(checked) =>
                                toggleDirectPermission(permission.code, checked === true)
                              }
                              disabled={saving}
                              className="mt-0.5"
                            />
                            <span className="grid gap-0.5">
                              <span className="font-mono text-xs font-medium text-foreground">
                                {permission.code}
                              </span>
                              <span className="text-xs text-muted-foreground">
                                {permission.description}
                              </span>
                            </span>
                          </label>
                        ))}
                      </div>
                    </div>
                  ))
                ) : (
                  <p className="text-xs text-muted-foreground">
                    No additional permissions are available for your account to grant.
                  </p>
                )}
              </div>

              <div className="flex items-center gap-2">
                <Checkbox
                  id="user-active"
                  checked={isActive}
                  onCheckedChange={(checked) => setIsActive(checked === true)}
                  disabled={saving || (editing && userId === currentUserId)}
                />
                <Label
                  htmlFor="user-active"
                  className="cursor-pointer font-normal text-muted-foreground"
                >
                  Account is active (can sign in)
                  {editing && userId === currentUserId
                    ? " — you cannot deactivate yourself"
                    : ""}
                </Label>
              </div>

              {editing && userId !== currentUserId ? (
                <div className="flex items-center gap-2">
                  <Checkbox
                    id="user-must-change-password"
                    checked={mustChangePassword}
                    onCheckedChange={(checked) => setMustChangePassword(checked === true)}
                    disabled={saving}
                  />
                  <Label
                    htmlFor="user-must-change-password"
                    className="cursor-pointer font-normal text-muted-foreground"
                  >
                    Require password change on next sign-in
                  </Label>
                </div>
              ) : null}

              <div className="flex items-center justify-end gap-2 pt-2">
                <Button
                  render={<Link href="/dashboard/users" />}
                  nativeButton={false}
                  variant="outline"
                  onClick={(event) => {
                    if (saving) event.preventDefault();
                  }}
                >
                  Cancel
                </Button>
                <Button
                  type="submit"
                  disabled={saving || assignableRoles.length === 0}
                >
                  {saving ? (
                    <>
                      <LoaderCircle className="animate-spin" aria-hidden="true" />
                      Saving…
                    </>
                  ) : editing ? (
                    "Save changes"
                  ) : (
                    "Invite user"
                  )}
                </Button>
              </div>
            </form>
          )}
        </CardContent>
      </Card>
    </div>
  );
}
