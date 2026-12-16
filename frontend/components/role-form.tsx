"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { ArrowLeft, CircleAlert, LoaderCircle, Shield } from "lucide-react";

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
import { Textarea } from "@/components/ui/textarea";
import {
  ApiError,
  createRole,
  listPermissions,
  listRoles,
  updateRole,
  type Permission,
  type Role,
} from "@/lib/api";
import { groupPermissions } from "@/lib/permission-groups";

function errorMessage(error: unknown, fallback: string) {
  return error instanceof ApiError ? error.message : fallback;
}

export function RoleForm({
  mode,
  roleId,
}: {
  mode: "create" | "edit";
  roleId?: string;
}) {
  const router = useRouter();
  const editing = mode === "edit";

  const [permissions, setPermissions] = useState<Permission[]>([]);
  const [loading, setLoading] = useState(true);
  const [loadError, setLoadError] = useState<string | null>(null);
  const [reloadKey, setReloadKey] = useState(0);

  const [name, setName] = useState("");
  const [description, setDescription] = useState("");
  const [selected, setSelected] = useState<string[]>([]);
  const [formError, setFormError] = useState<string | null>(null);
  const [saving, setSaving] = useState(false);

  useEffect(() => {
    let cancelled = false;

    async function load() {
      setLoading(true);
      setLoadError(null);
      try {
        const [nextPermissions, nextRoles] = await Promise.all([
          listPermissions(),
          editing ? listRoles() : Promise.resolve([] as Role[]),
        ]);
        if (cancelled) return;

        setPermissions(nextPermissions);

        if (editing) {
          const target = nextRoles.find((role) => role.id === roleId);
          if (!target) {
            setLoadError("Role not found. It may have been deleted.");
            return;
          }
          if (target.isSystem) {
            setLoadError("System roles cannot be edited.");
            return;
          }
          setName(target.name);
          setDescription(target.description);
          setSelected([...target.permissions]);
        } else {
          setName("");
          setDescription("");
          setSelected([]);
        }
      } catch (error) {
        if (!cancelled) {
          setLoadError(errorMessage(error, "Unable to load role details."));
        }
      } finally {
        if (!cancelled) setLoading(false);
      }
    }

    void load();
    return () => {
      cancelled = true;
    };
  }, [editing, roleId, reloadKey]);

  function togglePermission(code: string, checked: boolean) {
    setSelected((current) =>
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
    if (!trimmedName) {
      setFormError("Role name is required.");
      return;
    }

    setFormError(null);
    setSaving(true);
    try {
      const payload = {
        name: trimmedName,
        description: description.trim(),
        permissions: selected,
      };
      if (editing && roleId) {
        await updateRole(roleId, payload);
      } else {
        await createRole(payload);
      }
      router.push("/dashboard/roles");
      router.refresh();
    } catch (error) {
      setFormError(errorMessage(error, "Could not save the role. Please try again."));
      setSaving(false);
    }
  }

  const groups = groupPermissions(permissions);

  return (
    <div className="grid gap-6">
      <div className="grid gap-3">
        <Button
          render={<Link href="/dashboard/roles" />}
          nativeButton={false}
          variant="ghost"
          size="sm"
          className="-ml-2 w-fit"
        >
          <ArrowLeft aria-hidden="true" />
          Back to roles
        </Button>
        <div>
          <h1 className="text-2xl font-semibold tracking-tight">
            {editing ? "Edit role" : "New role"}
          </h1>
          <p className="mt-1.5 text-sm text-muted-foreground">
            {editing
              ? "Update the role name, description and permissions."
              : "Name the role and pick the permissions it grants."}
          </p>
        </div>
      </div>

      <Card className="max-w-2xl">
        <CardHeader>
          <div className="mb-1 flex size-10 items-center justify-center rounded-lg bg-primary/10 text-primary">
            <Shield className="size-5" aria-hidden="true" />
          </div>
          <CardTitle>Role details</CardTitle>
          <CardDescription>
            Administrators implicitly have every permission. Other roles only grant what is checked
            below.
          </CardDescription>
        </CardHeader>
        <CardContent>
          {loading ? (
            <div className="flex items-center justify-center gap-2 py-10 text-sm text-muted-foreground">
              <LoaderCircle className="size-4 animate-spin" aria-hidden="true" />
              Loading role…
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
                  render={<Link href="/dashboard/roles" />}
                  nativeButton={false}
                  variant="ghost"
                  size="sm"
                >
                  Back to roles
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

              <div className="grid gap-2">
                <Label htmlFor="role-name">Role name</Label>
                <Input
                  id="role-name"
                  value={name}
                  onChange={(event) => setName(event.target.value)}
                  placeholder="e.g. User Manager"
                  autoComplete="off"
                  disabled={saving}
                  className="h-9"
                />
                <p className="text-xs text-muted-foreground">
                  The slug is generated from the name and cannot be changed.
                </p>
              </div>

              <div className="grid gap-2">
                <Label htmlFor="role-description">Description (optional)</Label>
                <Textarea
                  id="role-description"
                  value={description}
                  onChange={(event) => setDescription(event.target.value)}
                  placeholder="What is this role responsible for?"
                  disabled={saving}
                  rows={2}
                />
              </div>

              <div className="grid gap-3">
                <span className="text-sm font-medium">Permissions</span>
                {groups.map((group) => (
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
                            checked={selected.includes(permission.code)}
                            onCheckedChange={(checked) =>
                              togglePermission(permission.code, checked === true)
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
                ))}
              </div>

              <div className="flex items-center justify-end gap-2 pt-2">
                <Button
                  render={<Link href="/dashboard/roles" />}
                  nativeButton={false}
                  variant="outline"
                  onClick={(event) => {
                    if (saving) event.preventDefault();
                  }}
                >
                  Cancel
                </Button>
                <Button type="submit" disabled={saving}>
                  {saving ? (
                    <>
                      <LoaderCircle className="animate-spin" aria-hidden="true" />
                      Saving…
                    </>
                  ) : editing ? (
                    "Save changes"
                  ) : (
                    "Create role"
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
