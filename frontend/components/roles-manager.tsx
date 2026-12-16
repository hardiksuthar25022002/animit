"use client";

import { useCallback, useEffect, useMemo, useState } from "react";
import { useRouter } from "next/navigation";
import {
  CircleAlert,
  LoaderCircle,
  MoreHorizontal,
  Pencil,
  Plus,
  Search,
  Shield,
  Trash2,
  Users,
  X,
} from "lucide-react";

import { SortableTableHead, TablePagination } from "@/components/data-table";
import { Alert, AlertDescription } from "@/components/ui/alert";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardHeader } from "@/components/ui/card";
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
  deleteRole,
  listRoles,
  type Role,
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

type RoleSortKey =
  | "name"
  | "description"
  | "permissions"
  | "users"
  | "createdAt";

const ROLE_SORT_ACCESSORS: SortAccessors<Role, RoleSortKey> = {
  name: (role) => role.name,
  description: (role) => role.description,
  permissions: (role) =>
    role.permissions.map((code) => permissionLabel(code)).join(", "),
  users: (role) => role.userCount,
  createdAt: (role) => timestampOf(role.createdAt),
};

function errorMessage(error: unknown, fallback: string) {
  return error instanceof ApiError ? error.message : fallback;
}

export function RolesManager({
  canCreate,
  canUpdate,
  canDelete,
}: {
  canCreate: boolean;
  canUpdate: boolean;
  canDelete: boolean;
}) {
  const router = useRouter();
  const [roles, setRoles] = useState<Role[]>([]);
  const [loading, setLoading] = useState(true);
  const [loadError, setLoadError] = useState<string | null>(null);
  const [search, setSearch] = useState("");
  const [typeFilter, setTypeFilter] = useState<"all" | "system" | "custom">("all");
  const [sort, setSort] = useState<SortState<RoleSortKey>>({
    key: "name",
    direction: "asc",
  });
  const [page, setPage] = useState(1);
  const [pageSize, setPageSize] = useState<number>(DEFAULT_PAGE_SIZE);

  const [deleteTarget, setDeleteTarget] = useState<Role | null>(null);
  const [deleteError, setDeleteError] = useState<string | null>(null);
  const [deleting, setDeleting] = useState(false);

  const load = useCallback(async (silent = false) => {
    if (!silent) setLoading(true);
    setLoadError(null);
    try {
      const nextRoles = await listRoles();
      setRoles(nextRoles);
    } catch (error) {
      setLoadError(errorMessage(error, "Unable to load roles."));
    } finally {
      if (!silent) setLoading(false);
    }
  }, []);

  useEffect(() => {
    void load();
  }, [load]);

  async function handleDelete() {
    if (!deleteTarget || deleting) return;
    setDeleteError(null);
    setDeleting(true);
    try {
      await deleteRole(deleteTarget.id);
      setDeleteTarget(null);
      await load(true);
      router.refresh();
    } catch (error) {
      setDeleteError(errorMessage(error, "Could not delete the role."));
    } finally {
      setDeleting(false);
    }
  }

  const query = search.trim().toLowerCase();
  const filtered = useMemo(() => {
    return roles.filter((role) => {
      if (typeFilter === "system" && !role.isSystem) return false;
      if (typeFilter === "custom" && role.isSystem) return false;

      if (!query) return true;
      return (
        role.name.toLowerCase().includes(query) ||
        role.slug.toLowerCase().includes(query) ||
        role.description.toLowerCase().includes(query) ||
        role.permissions.some(
          (code) =>
            code.toLowerCase().includes(query) ||
            permissionLabel(code).toLowerCase().includes(query),
        )
      );
    });
  }, [roles, query, typeFilter]);

  const sorted = useMemo(
    () => sortRows(filtered, sort, ROLE_SORT_ACCESSORS),
    [filtered, sort],
  );
  const pagination = paginateRows(sorted, page, pageSize);

  useEffect(() => {
    setPage(1);
  }, [query, typeFilter, sort, pageSize]);

  useEffect(() => {
    setPage((current) => Math.min(current, pagination.totalPages));
  }, [pagination.totalPages]);

  function handleSort(key: RoleSortKey, initialDirection: SortDirection = "asc") {
    setSort((current) => nextSort(current, key, initialDirection));
  }

  function clearFilters() {
    setSearch("");
    setTypeFilter("all");
  }

  const hasActiveFilters = query !== "" || typeFilter !== "all";
  const typeItems = [
    { label: "All types", value: "all" },
    { label: "System", value: "system" },
    { label: "Custom", value: "custom" },
  ];

  return (
    <div className="grid gap-6">
      <div className="flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">
        <div>
          <h1 className="text-2xl font-semibold tracking-tight">Role management</h1>
          <p className="mt-1.5 text-sm text-muted-foreground">
            Define roles and choose which permissions each role grants. Administrators implicitly have every permission.
          </p>
        </div>
        {canCreate ? (
          <Button type="button" onClick={() => router.push("/dashboard/roles/new")}>
            <Plus aria-hidden="true" />
            New role
          </Button>
        ) : null}
      </div>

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
                placeholder="Search roles…"
                aria-label="Search roles"
                className="h-9 pl-8"
              />
            </div>
            <Select
              items={typeItems}
              value={typeFilter}
              onValueChange={(value) => {
                if (value === "all" || value === "system" || value === "custom") {
                  setTypeFilter(value);
                }
              }}
            >
              <SelectTrigger aria-label="Filter by role type" className="h-9 w-full sm:w-40">
                <SelectValue placeholder="All types" />
              </SelectTrigger>
              <SelectContent>
                {typeItems.map((item) => (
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
            {filtered.length} of {roles.length} role{roles.length === 1 ? "" : "s"}
          </span>
        </CardHeader>
        <CardContent className="px-0">
          {loading ? (
            <div className="flex items-center justify-center gap-2 border-t py-12 text-sm text-muted-foreground">
              <LoaderCircle className="size-4 animate-spin" aria-hidden="true" />
              Loading roles…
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
                    label="Role"
                    sortKey="name"
                    sort={sort}
                    onSort={handleSort}
                    className="pl-4"
                  />
                  <SortableTableHead
                    label="Description"
                    sortKey="description"
                    sort={sort}
                    onSort={handleSort}
                    className="hidden md:table-cell"
                  />
                  <SortableTableHead
                    label="Permissions"
                    sortKey="permissions"
                    sort={sort}
                    onSort={handleSort}
                  />
                  <SortableTableHead
                    label="Users"
                    sortKey="users"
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
                    className="hidden lg:table-cell"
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
                      {roles.length === 0
                        ? "No roles yet. Create a role to start assigning permissions."
                        : "No roles match your filters."}
                    </TableCell>
                  </TableRow>
                ) : (
                  pagination.items.map((role) => {
                    const canManage =
                      !role.isSystem && (canUpdate || canDelete);
                    return (
                      <TableRow key={role.id}>
                        <TableCell className="pl-4">
                          <div className="flex items-center gap-3">
                            <span className="flex size-8 shrink-0 items-center justify-center rounded-full bg-primary/10 text-primary">
                              <Shield className="size-4" aria-hidden="true" />
                            </span>
                            <div className="min-w-0">
                              <div className="flex items-center gap-1.5">
                                <span className="truncate font-medium">{role.name}</span>
                                {role.isSystem ? (
                                  <Badge variant="secondary" className="h-4 px-1.5 text-[10px]">
                                    System
                                  </Badge>
                                ) : null}
                              </div>
                              <code className="block truncate font-mono text-xs text-muted-foreground">
                                {role.slug}
                              </code>
                            </div>
                          </div>
                        </TableCell>
                        <TableCell className="hidden max-w-xs text-sm text-muted-foreground md:table-cell">
                          <span className="line-clamp-2">
                            {role.description || "No description provided."}
                          </span>
                        </TableCell>
                        <TableCell>
                          {role.permissions.length > 0 ? (
                            <div className="flex max-w-sm flex-wrap gap-1">
                              {role.permissions.map((code) => (
                                <Badge
                                  key={code}
                                  variant="outline"
                                  className="font-normal text-[11px]"
                                >
                                  {permissionLabel(code)}
                                </Badge>
                              ))}
                            </div>
                          ) : (
                            <span className="text-xs text-muted-foreground">
                              No permissions
                            </span>
                          )}
                        </TableCell>
                        <TableCell>
                          <span className="inline-flex items-center gap-1.5 text-sm text-muted-foreground">
                            <Users className="size-3.5" aria-hidden="true" />
                            {role.userCount}
                          </span>
                        </TableCell>
                        <TableCell className="hidden text-sm text-muted-foreground lg:table-cell">
                          {formatTableDate(role.createdAt)}
                        </TableCell>
                        {canUpdate || canDelete ? (
                          <TableCell className="pr-4 text-right">
                            {canManage ? (
                              <DropdownMenu>
                                <DropdownMenuTrigger
                                  aria-label={`Actions for ${role.name}`}
                                  className="inline-flex size-8 items-center justify-center rounded-lg text-muted-foreground outline-none transition-colors hover:bg-muted hover:text-foreground focus-visible:ring-3 focus-visible:ring-ring/50"
                                >
                                  <MoreHorizontal className="size-4" aria-hidden="true" />
                                </DropdownMenuTrigger>
                                <DropdownMenuContent align="end" className="w-40">
                                  {canUpdate ? (
                                    <DropdownMenuItem
                                      onClick={() =>
                                        router.push(`/dashboard/roles/${role.id}/edit`)
                                      }
                                      className="cursor-pointer"
                                    >
                                      <Pencil aria-hidden="true" />
                                      Edit role
                                    </DropdownMenuItem>
                                  ) : null}
                                  {canDelete ? (
                                    <>
                                      {canUpdate ? <DropdownMenuSeparator /> : null}
                                      <DropdownMenuItem
                                        variant="destructive"
                                        onClick={() => {
                                          setDeleteError(null);
                                          setDeleteTarget(role);
                                        }}
                                        className="cursor-pointer"
                                      >
                                        <Trash2 aria-hidden="true" />
                                        Delete role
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
                itemLabel={`role${pagination.totalItems === 1 ? "" : "s"}`}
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
            <DialogTitle>Delete role</DialogTitle>
            <DialogDescription>
              Are you sure you want to delete{" "}
              <span className="font-medium text-foreground">{deleteTarget?.name}</span>? This cannot
              be undone.
            </DialogDescription>
          </DialogHeader>
          {deleteTarget && deleteTarget.userCount > 0 ? (
            <Alert>
              <CircleAlert aria-hidden="true" />
              <AlertDescription>
                This role is assigned to {deleteTarget.userCount} user
                {deleteTarget.userCount === 1 ? "" : "s"}. Reassign them to another role before
                deleting.
              </AlertDescription>
            </Alert>
          ) : null}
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
              disabled={deleting || (deleteTarget?.userCount ?? 0) > 0}
            >
              {deleting ? (
                <>
                  <LoaderCircle className="animate-spin" aria-hidden="true" />
                  Deleting…
                </>
              ) : (
                "Delete role"
              )}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </div>
  );
}
