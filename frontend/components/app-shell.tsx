"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import { usePathname } from "next/navigation";
import {
  LayoutDashboard,
  Menu,
  Shield,
  ShieldCheck,
  UserRound,
  Users,
  X,
} from "lucide-react";

import { BrandMark } from "@/components/brand-mark";
import { UserMenu } from "@/components/user-menu";
import { Avatar, AvatarFallback } from "@/components/ui/avatar";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import type { User } from "@/lib/api";
import { hasPermission, PERMISSIONS } from "@/lib/permissions";
import { cn } from "@/lib/utils";

type NavItem = {
  href: string;
  label: string;
  icon: React.ComponentType<{ className?: string; "aria-hidden"?: boolean | "true" }>;
};

const WORKSPACE_ITEMS: NavItem[] = [
  { href: "/dashboard", label: "Overview", icon: LayoutDashboard },
];

function adminItems(user: User): NavItem[] {
  const items: NavItem[] = [];
  if (hasPermission(user, PERMISSIONS.USERS_VIEW)) {
    items.push({ href: "/dashboard/users", label: "Users", icon: Users });
  }
  if (hasPermission(user, PERMISSIONS.ROLES_VIEW)) {
    items.push({ href: "/dashboard/roles", label: "Roles", icon: Shield });
  }
  return items;
}

const PAGE_TITLES: Record<string, string> = {
  "/dashboard": "Overview",
  "/dashboard/account": "Account",
  "/dashboard/security": "Security",
  "/dashboard/users": "Users",
  "/dashboard/roles": "Roles",
};

function initials(name: string) {
  const parts = name.trim().split(/\s+/).filter(Boolean);
  if (parts.length === 0) return "?";
  if (parts.length === 1) return parts[0].slice(0, 2).toUpperCase();
  return (parts[0][0] + parts[parts.length - 1][0]).toUpperCase();
}

function NavLink({
  item,
  pathname,
  onNavigate,
}: {
  item: NavItem;
  pathname: string;
  onNavigate?: () => void;
}) {
  const active =
    pathname === item.href ||
    (item.href !== "/dashboard" && pathname.startsWith(`${item.href}/`));
  const Icon = item.icon;
  return (
    <Link
      href={item.href}
      onClick={onNavigate}
      aria-current={active ? "page" : undefined}
      className={cn(
        "flex items-center gap-3 rounded-lg px-3 py-2 text-sm outline-none transition-colors focus-visible:ring-3 focus-visible:ring-ring/50",
        active
          ? "bg-sidebar-accent font-medium text-sidebar-accent-foreground"
          : "text-sidebar-foreground/70 hover:bg-sidebar-accent/60 hover:text-sidebar-foreground",
      )}
    >
      <Icon className="size-4 shrink-0" aria-hidden="true" />
      {item.label}
    </Link>
  );
}

function SidebarContent({
  user,
  pathname,
  onNavigate,
}: {
  user: User;
  pathname: string;
  onNavigate?: () => void;
}) {
  const administration = adminItems(user);

  return (
    <div className="flex h-full flex-col">
      <div className="flex h-16 shrink-0 items-center border-b border-sidebar-border px-5">
        <BrandMark />
      </div>

      <nav aria-label="Main navigation" className="flex-1 space-y-1 px-3 py-4">
        <p className="px-3 pb-2 text-[11px] font-medium tracking-wider text-muted-foreground uppercase">
          Workspace
        </p>
        {WORKSPACE_ITEMS.map((item) => (
          <NavLink key={item.href} item={item} pathname={pathname} onNavigate={onNavigate} />
        ))}
        <NavLink
          item={{ href: "/dashboard/account", label: "Account", icon: UserRound }}
          pathname={pathname}
          onNavigate={onNavigate}
        />
        <NavLink
          item={{ href: "/dashboard/security", label: "Security", icon: ShieldCheck }}
          pathname={pathname}
          onNavigate={onNavigate}
        />

        {administration.length > 0 ? (
          <>
            <p className="px-3 pt-5 pb-2 text-[11px] font-medium tracking-wider text-muted-foreground uppercase">
              Administration
            </p>
            {administration.map((item) => (
              <NavLink key={item.href} item={item} pathname={pathname} onNavigate={onNavigate} />
            ))}
          </>
        ) : null}
      </nav>

      <div className="shrink-0 border-t border-sidebar-border p-3">
        <div className="flex items-center gap-3 rounded-lg bg-sidebar-accent/60 px-3 py-2.5">
          <Avatar size="sm">
            <AvatarFallback className="bg-primary/10 text-[11px] font-medium text-primary">
              {initials(user.name)}
            </AvatarFallback>
          </Avatar>
          <div className="min-w-0">
            <p className="truncate text-sm font-medium">{user.name}</p>
            <p className="truncate text-xs text-muted-foreground">{user.email}</p>
            <Badge variant="outline" className="mt-1 h-4 px-1.5 text-[10px] font-normal">
              {user.role.name}
            </Badge>
          </div>
        </div>
      </div>
    </div>
  );
}

export function AppShell({
  user,
  children,
}: {
  user: User;
  children: React.ReactNode;
}) {
  const pathname = usePathname();
  const [mobileOpen, setMobileOpen] = useState(false);
  const pageTitle =
    pathname === "/dashboard/users/new"
      ? "Add user"
      : /^\/dashboard\/users\/[^/]+\/edit$/.test(pathname)
        ? "Edit user"
        : pathname === "/dashboard/roles/new"
          ? "New role"
          : /^\/dashboard\/roles\/[^/]+\/edit$/.test(pathname)
            ? "Edit role"
            : (PAGE_TITLES[pathname] ?? "Dashboard");

  useEffect(() => {
    if (!mobileOpen) return;
    const onKeyDown = (event: KeyboardEvent) => {
      if (event.key === "Escape") setMobileOpen(false);
    };
    window.addEventListener("keydown", onKeyDown);
    return () => window.removeEventListener("keydown", onKeyDown);
  }, [mobileOpen]);

  return (
    // The shell owns the viewport; only <main> below is allowed to scroll.
    <div className="h-svh w-full overflow-hidden bg-zinc-50 dark:bg-zinc-950">
      {/* Fixed sidebar (desktop) */}
      <aside className="fixed inset-y-0 left-0 z-30 hidden w-64 border-r border-sidebar-border bg-sidebar md:block">
        <SidebarContent user={user} pathname={pathname} />
      </aside>

      {/* Mobile sidebar drawer */}
      {mobileOpen ? (
        <div className="fixed inset-0 z-50 md:hidden">
          <div
            className="absolute inset-0 bg-black/50"
            onClick={() => setMobileOpen(false)}
            aria-hidden="true"
          />
          <aside className="absolute inset-y-0 left-0 flex w-64 flex-col border-r border-sidebar-border bg-sidebar shadow-xl">
            <Button
              type="button"
              variant="ghost"
              size="icon-sm"
              onClick={() => setMobileOpen(false)}
              aria-label="Close navigation"
              className="absolute top-4 right-3 z-10"
            >
              <X aria-hidden="true" />
            </Button>
            <SidebarContent
              user={user}
              pathname={pathname}
              onNavigate={() => setMobileOpen(false)}
            />
          </aside>
        </div>
      ) : null}

      {/* Content column, offset for the fixed sidebar */}
      <div className="flex h-svh flex-col md:pl-64">
        {/* Fixed topbar: sits outside the scroll container */}
        <header className="flex h-16 shrink-0 items-center justify-between gap-4 border-b bg-background px-4 sm:px-6">
          <div className="flex min-w-0 items-center gap-2">
            <Button
              type="button"
              variant="ghost"
              size="icon"
              className="md:hidden"
              onClick={() => setMobileOpen(true)}
              aria-label="Open navigation"
            >
              <Menu aria-hidden="true" />
            </Button>
            <div className="flex min-w-0 flex-col">
              <span className="truncate text-sm leading-tight font-medium">
                {pageTitle}
              </span>
              <span className="truncate text-xs text-muted-foreground">
                Animit workspace
              </span>
            </div>
          </div>
          <UserMenu name={user.name} email={user.email} />
        </header>

        {/* The only scrollable region in the app */}
        <main className="min-h-0 flex-1 overflow-y-auto overscroll-contain">
          <div className="mx-auto w-full max-w-5xl px-4 py-8 sm:px-6">
            {children}
          </div>
        </main>
      </div>
    </div>
  );
}
