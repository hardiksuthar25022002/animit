"use client";

import { useCallback, useEffect, useMemo, useState } from "react";
import { useRouter } from "next/navigation";
import {
  CircleAlert,
  LoaderCircle,
  MoreHorizontal,
  Pencil,
  Plus,
  Power,
  Search,
  Trash2,
  X,
} from "lucide-react";

import { SortableTableHead, TablePagination } from "@/components/data-table";
import { Alert, AlertDescription } from "@/components/ui/alert";
import { Avatar, AvatarFallback } from "@/components/ui/avatar";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import {
  Card,
  CardContent,
  CardHeader,
} from "@/components/ui/card";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import { Input } from "@/components/ui/input";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import {
  ApiError,
  deleteUser,
  listRoles,
  listUsers,
  updateUser,
  type Role,
  type User,
} from "@/lib/api";
import { permissionLabel } from "@/lib/permission-groups";
import {
  DEFAULT_PAGE_SIZE,
  formatTableDate,
  nextSort,
  paginateRows,
  sortRows,
  timestampOf,
  type SortAccessors,
  type SortDirection,
  type SortState,
} from "@/lib/table";
import { cn } from "@/lib/utils";

type UserSortKey =
  | "name"
  | "role"
  | "directPermissions"
  | "status"
  | "createdAt";

const USER_SORT_ACCESSORS: SortAccessors<User, UserSortKey> = {
  name: (user) => user.name,
  role: (user) => user.role.name,
  directPermissions: (user) =>
    user.directPermissions.map((code) => permissionLabel(code)).join(", "),
  status: (user) => user.isActive,
  createdAt: (user) => timestampOf(user.createdAt),
};

function initials(name: string) {
  const parts = name.trim().split(/\s+/).filter(Boolean);
  if (parts.length === 0) return "?";
  if (parts.length === 1) return parts[0].slice(0, 2).toUpperCase();
  return (parts[0][0] + parts[parts.length - 1][0]).toUpperCase();
}

function errorMessage(error: unknown, fallback: string) {
  return error instanceof ApiError ? error.message : fallback;
}

export function UsersManager({
  currentUserId,
  canCreate,
  canUpdate,
  canDelete,
  isAdmin,
  actorPermissions,
}: {
  currentUserId: string;
  canCreate: boolean;
  canUpdate: boolean;
  canDelete: boolean;
  isAdmin: boolean;
  actorPermissions: string[];
}) {
  const router = useRouter();
  const [users, setUsers] = useState<User[]>([]);
  const [roles, setRoles] = useState<Role[]>([]);
  const [loading, setLoading] = useState(true);
  const [loadError, setLoadError] = useState<string | null>(null);
  const [actionError, setActionError] = useState<string | null>(null);
  const [search, setSearch] = useState("");
  const [roleFilter, setRoleFilter] = useState("all");
  const [statusFilter, setStatusFilter] = useState<
    "all" | "active" | "inactive" | "pending"
  >("all");
  const [sort, setSort] = useState<SortState<UserSortKey>>({
    key: "createdAt",
    direction: "desc",
  });
  const [page, setPage] = useState(1);
  const [pageSize, setPageSize] = useState<number>(DEFAULT_PAGE_SIZE);
  const [busyId, setBusyId] = useState<string | null>(null);

  const [deleteTarget, setDeleteTarget] = useState<User | null>(null);
  const [deleteError, setDeleteError] = useState<string | null>(null);
  const [deleting, setDeleting] = useState(false);

  const load = useCallback(async (silent = false) => {
    if (!silent) setLoading(true);
    setLoadError(null);
    try {
      const [nextUsers, nextRoles] = await Promise.all([listUsers(), listRoles()]);
      setUsers(nextUsers);
      setRoles(nextRoles);
    } catch (error) {
      setLoadError(errorMessage(error, "Unable to load users."));
    } finally {
      if (!silent) setLoading(false);
    }
  }, []);

  useEffect(() => {
    void load();
  }, [load]);

  // Mirrors the API's escalation guards so the UI doesn't offer actions that
  // will be rejected: non-admins can only assign roles/manage users whose
  // permissions are a subset of their own.
  function canManageUser(target: User) {
    if (isAdmin) return true;
    if (target.role.slug === "admin") return false;
    return target.permissions.every((code) => actorPermissions.includes(code));
  }

  const assignableRoles = roles.filter(
    (role) =>
      isAdmin ||
      (role.slug !== "admin" &&
        !role.isSystem &&
        role.permissions.every((code) => actorPermissions.includes(code))),
  );

  async function handleToggleActive(user: User) {
    if (busyId) return;
    setActionError(null);
    setBusyId(user.id);
    try {
      await updateUser(user.id, { isActive: !user.isActive });
      await load(true);
      router.refresh();
    } catch (error) {
      setActionError(errorMessage(error, "Could not update the user's status."));
    } finally {
      setBusyId(null);
    }
  }

  async function handleDelete() {
    if (!deleteTarget || deleting) return;
    setDeleteError(null);
    setDeleting(true);
    try {
      await deleteUser(deleteTarget.id);
      setDeleteTarget(null);
      await load(true);
      router.refresh();
    } catch (error) {
      setDeleteError(errorMessage(error, "Could not delete the user."));
    } finally {
      setDeleting(false);
    }
  }

  const query = search.trim().toLowerCase();
  const filtered = useMemo(() => {
    return users.filter((user) => {
      if (roleFilter !== "all" && user.role.id !== roleFilter) return false;
      if (statusFilter === "active" && !user.isActive) return false;
      if (statusFilter === "inactive" && user.isActive) return false;
      if (statusFilter === "pending" && !user.mustChangePassword) return false;

      if (!query) return true;
      return (
        user.name.toLowerCase().includes(query) ||
        user.email.toLowerCase().includes(query) ||
        user.role.name.toLowerCase().includes(query) ||
        user.directPermissions.some(
          (code) =>
            code.toLowerCase().includes(query) ||
            permissionLabel(code).toLowerCase().includes(query),
        )
      );
    });
  }, [users, query, roleFilter, statusFilter]);

  const sorted = useMemo(
    () => sortRows(filtered, sort, USER_SORT_ACCESSORS),
    [filtered, sort],
  );
  const pagination = paginateRows(sorted, page, pageSize);

  useEffect(() => {
    setPage(1);
  }, [query, roleFilter, statusFilter, sort, pageSize]);

  useEffect(() => {
    setPage((current) => Math.min(current, pagination.totalPages));
  }, [pagination.totalPages]);

  function handleSort(key: UserSortKey, initialDirection: SortDirection = "asc") {
    setSort((current) => nextSort(current, key, initialDirection));
  }

  function clearFilters() {
    setSearch("");
    setRoleFilter("all");
    setStatusFilter("all");
  }

  const hasActiveFilters =
    query !== "" || roleFilter !== "all" || statusFilter !== "all";
  const roleItems = [
    { label: "All roles", value: "all" },
    ...roles.map((role) => ({ label: role.name, value: role.id })),
  ];
  const statusItems = [
    { label: "All statuses", value: "all" },
    { label: "Active", value: "active" },
    { label: "Inactive", value: "inactive" },
    { label: "Password change pending", value: "pending" },
  ];

  return (
    <div className="grid gap-6">
      <div className="flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">
        <div>
          <h1 className="text-2xl font-semibold tracking-tight">User management</h1>
          <p className="mt-1.5 text-sm text-muted-foreground">
            Create accounts, assign roles, and control who can sign in. There is no public sign-up page.
          </p>
        </div>
        {canCreate ? (
          <Button
            type="button"
            onClick={() => router.push("/dashboard/users/new")}
            disabled={assignableRoles.length === 0}
          >
            <Plus aria-hidden="true" />
            Invite user
          </Button>
        ) : null}
      </div>

      {actionError ? (
        <Alert variant="destructive">
          <CircleAlert aria-hidden="true" />
          <AlertDescription>{actionError}</AlertDescription>
        </Alert>
      ) : null}

      <Card>
        <CardHeader className="flex flex-col gap-3 xl:flex-row xl:items-center xl:justify-between">
          <div className="flex flex-col gap-2 sm:flex-row sm:flex-wrap sm:items-center">
            <div className="relative w-full sm:max-w-xs">
              <Search
                className="pointer-events-none absolute top-1/2 left-2.5 size-4 -translate-y-1/2 text-muted-foreground"
                aria-hidden="true"
              />
              <Input
                type="search"
                value={search}
                onChange={(event) => setSearch(event.target.value)}
                placeholder="Search users…"
                aria-label="Search users"
                className="h-9 pl-8"
              />
            </div>
            <Select
              items={roleItems}
              value={roleFilter}
              onValueChange={(value) =>
                setRoleFilter(typeof value === "string" ? value : "all")
              }
            >
              <SelectTrigger aria-label="Filter by role" className="h-9 w-full sm:w-40">
                <SelectValue placeholder="All roles" />
              </SelectTrigger>
              <SelectContent>
                {roleItems.map((item) => (
                  <SelectItem key={item.value} value={item.value}>
                    {item.label}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
            <Select
              items={statusItems}
              value={statusFilter}
              onValueChange={(value) => {
                if (
                  value === "all" ||
                  value === "active" ||
                  value === "inactive" ||
                  value === "pending"
                ) {
                  setStatusFilter(value);
                }
              }}
            >
              <SelectTrigger aria-label="Filter by status" className="h-9 w-full sm:w-48">
                <SelectValue placeholder="All statuses" />
              </SelectTrigger>
              <SelectContent>
                {statusItems.map((item) => (
                  <SelectItem key={item.value} value={item.value}>
                    {item.label}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
            {hasActiveFilters ? (
              <Button
                type="button"
                variant="ghost"
                size="sm"
                onClick={clearFilters}
                className="h-9"
              >
                <X aria-hidden="true" />
                Clear
              </Button>
            ) : null}
          </div>
          <span className="text-sm whitespace-nowrap text-muted-foreground">
            {filtered.length} of {users.length} user{users.length === 1 ? "" : "s"}
          </span>
        </CardHeader>
        <CardContent className="px-0">
          {loading ? (
            <div className="flex items-center justify-center gap-2 border-t py-12 text-sm text-muted-foreground">
              <LoaderCircle className="size-4 animate-spin" aria-hidden="true" />
              Loading users…
            </div>
          ) : loadError ? (
            <div className="border-t p-4">
              <Alert variant="destructive">
                <CircleAlert aria-hidden="true" />
                <AlertDescription>{loadError}</AlertDescription>
              </Alert>
              <Button
                type="button"
                variant="outline"
                size="sm"
                className="mt-3"
                onClick={() => void load()}
              >
                Try again
              </Button>
            </div>
          ) : (
            <>
            <Table>
              <TableHeader>
                <TableRow>
                  <SortableTableHead
                    label="User"
                    sortKey="name"
                    sort={sort}
                    onSort={handleSort}
                    className="pl-4"
                  />
                  <SortableTableHead
                    label="Role"
                    sortKey="role"
                    sort={sort}
                    onSort={handleSort}
                  />
                  <SortableTableHead
                    label="Direct permissions"
                    sortKey="directPermissions"
                    sort={sort}
                    onSort={handleSort}
                    className="hidden md:table-cell"
                  />
                  <SortableTableHead
                    label="Status"
                    sortKey="status"
                    sort={sort}
                    onSort={handleSort}
                    initialDirection="desc"
                  />
                  <SortableTableHead
                    label="Created"
                    sortKey="createdAt"
                    sort={sort}
                    onSort={handleSort}
                    initialDirection="desc"
                    className="hidden sm:table-cell"
                  />
                  {canUpdate || canDelete ? (
                    <TableHead className="pr-4 text-right">Actions</TableHead>
                  ) : null}
                </TableRow>
              </TableHeader>
              <TableBody>
                {filtered.length === 0 ? (
                  <TableRow>
                    <TableCell
                      colSpan={canUpdate || canDelete ? 6 : 5}
                      className="h-24 text-center text-muted-foreground"
                    >
                      No users match your filters.
                    </TableCell>
                  </TableRow>
                ) : (
                  pagination.items.map((user) => {
                    const isSelf = user.id === currentUserId;
                    const manageable = canManageUser(user);
                    const showDropdown =
                      manageable &&
                      (canUpdate || (canDelete && !isSelf));
                    return (
                      <TableRow key={user.id}>
                        <TableCell className="pl-4">
                          <div className="flex items-center gap-3">
                            <Avatar size="sm">
                              <AvatarFallback className="bg-primary/10 text-[11px] font-medium text-primary">
                                {initials(user.name)}
                              </AvatarFallback>
                            </Avatar>
                            <div className="min-w-0">
                              <div className="flex items-center gap-1.5">
                                <span className="truncate font-medium">{user.name}</span>
                                {isSelf ? (
                                  <Badge variant="secondary" className="h-4 px-1.5 text-[10px]">
                                    You
                                  </Badge>
                                ) : null}
                              </div>
                              <span className="block truncate text-xs text-muted-foreground">
                                {user.email}
                              </span>
                            </div>
                          </div>
                        </TableCell>
                        <TableCell>
                          <Badge variant="outline">{user.role.name}</Badge>
                        </TableCell>
                        <TableCell className="hidden md:table-cell">
                          {user.directPermissions.length > 0 ? (
                            <div className="flex max-w-xs flex-wrap gap-1">
                              {user.directPermissions.map((code) => (
                                <Badge
                                  key={code}
                                  variant="outline"
                                  className="border-primary/30 bg-primary/5 font-normal text-[11px]"
                                >
                                  {permissionLabel(code)}
                                </Badge>
                              ))}
                            </div>
                          ) : (
                            <span className="text-xs text-muted-foreground/60">—</span>
                          )}
                        </TableCell>
                        <TableCell>
                          <div className="flex flex-wrap items-center gap-1.5">
                            <Badge
                              variant="outline"
                              className={cn(
                                "gap-1.5",
                                user.isActive
                                  ? "border-emerald-500/30 bg-emerald-500/10 text-emerald-700 dark:text-emerald-400"
                                  : "bg-muted text-muted-foreground",
                              )}
                            >
                              <span
                                className={cn(
                                  "size-1.5 rounded-full",
                                  user.isActive ? "bg-emerald-500" : "bg-muted-foreground/60",
                                )}
                                aria-hidden="true"
                              />
                              {user.isActive ? "Active" : "Inactive"}
                            </Badge>
                            {user.mustChangePassword ? (
                              <Badge
                                variant="outline"
                                className="border-amber-500/30 bg-amber-500/10 text-amber-700 dark:text-amber-400"
                              >
                                Password change pending
                              </Badge>
                            ) : null}
                          </div>
                        </TableCell>
                        <TableCell className="hidden text-sm text-muted-foreground sm:table-cell">
                          {formatTableDate(user.createdAt)}
                        </TableCell>
                        {canUpdate || canDelete ? (
                          <TableCell className="pr-4 text-right">
                            {showDropdown ? (
                              <DropdownMenu>
                                <DropdownMenuTrigger
                                  aria-label={`Actions for ${user.name}`}
                                  disabled={busyId === user.id}
                                  className="inline-flex size-8 items-center justify-center rounded-lg text-muted-foreground outline-none transition-colors hover:bg-muted hover:text-foreground focus-visible:ring-3 focus-visible:ring-ring/50 disabled:opacity-50"
                                >
                                  {busyId === user.id ? (
                                    <LoaderCircle className="size-4 animate-spin" aria-hidden="true" />
                                  ) : (
                                    <MoreHorizontal className="size-4" aria-hidden="true" />
                                  )}
                                </DropdownMenuTrigger>
                                <DropdownMenuContent align="end" className="w-44">
                                  {canUpdate ? (
                                    <DropdownMenuItem
                                      onClick={() =>
                                        router.push(`/dashboard/users/${user.id}/edit`)
                                      }
                                      className="cursor-pointer"
                                    >
                                      <Pencil aria-hidden="true" />
                                      Edit user
                                    </DropdownMenuItem>
                                  ) : null}
                                  {canUpdate && !isSelf ? (
                                    <DropdownMenuItem
                                      onClick={() => void handleToggleActive(user)}
                                      className="cursor-pointer"
                                    >
                                      <Power aria-hidden="true" />
                                      {user.isActive ? "Deactivate" : "Activate"}
                                    </DropdownMenuItem>
                                  ) : null}
                                  {canDelete && !isSelf ? (
                                    <>
                                      <DropdownMenuSeparator />
                                      <DropdownMenuItem
                                        variant="destructive"
                                        onClick={() => {
                                          setDeleteError(null);
                                          setDeleteTarget(user);
                                        }}
                                        className="cursor-pointer"
                                      >
                                        <Trash2 aria-hidden="true" />
                                        Delete user
                                      </DropdownMenuItem>
                                    </>
                                  ) : null}
                                </DropdownMenuContent>
                              </DropdownMenu>
                            ) : (
                              <span className="text-xs text-muted-foreground/60">—</span>
                            )}
                          </TableCell>
                        ) : null}
                      </TableRow>
                    );
                  })
                )}
              </TableBody>
            </Table>
            {pagination.totalItems > 0 ? (
              <TablePagination
                page={pagination.page}
                totalPages={pagination.totalPages}
                pageSize={pagination.pageSize}
                totalItems={pagination.totalItems}
                startIndex={pagination.startIndex}
                endIndex={pagination.endIndex}
                onPageChange={setPage}
                onPageSizeChange={setPageSize}
                itemLabel={`user${pagination.totalItems === 1 ? "" : "s"}`}
              />
            ) : null}
            </>
          )}
        </CardContent>
      </Card>

      {/* Delete confirmation dialog */}
      <Dialog
        open={deleteTarget !== null}
        onOpenChange={(open) => {
          if (!deleting && !open) {
            setDeleteTarget(null);
            setDeleteError(null);
          }
        }}
      >
        <DialogContent className="sm:max-w-sm">
          <DialogHeader>
            <DialogTitle>Delete user</DialogTitle>
            <DialogDescription>
              Are you sure you want to delete{" "}
              <span className="font-medium text-foreground">{deleteTarget?.name}</span> (
              {deleteTarget?.email})? This permanently removes their access and cannot be undone.
            </DialogDescription>
          </DialogHeader>
          {deleteError ? (
            <Alert variant="destructive">
              <CircleAlert aria-hidden="true" />
              <AlertDescription>{deleteError}</AlertDescription>
            </Alert>
          ) : null}
          <DialogFooter>
            <Button
              type="button"
              variant="outline"
              onClick={() => {
                setDeleteTarget(null);
                setDeleteError(null);
              }}
              disabled={deleting}
            >
              Cancel
            </Button>
            <Button
              type="button"
              variant="destructive"
              onClick={() => void handleDelete()}
              disabled={deleting}
            >
              {deleting ? (
                <>
                  <LoaderCircle className="animate-spin" aria-hidden="true" />
                  Deleting…
                </>
              ) : (
                "Delete user"
              )}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </div>
  );
}
