import { redirect } from "next/navigation";
import {
  ArrowRight,
  CheckCircle2,
  KeyRound,
  Mail,
  Shield,
  ShieldCheck,
  UserRound,
  Users,
} from "lucide-react";
import Link from "next/link";

import { Avatar, AvatarFallback } from "@/components/ui/avatar";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import { Separator } from "@/components/ui/separator";
import { hasPermission, PERMISSIONS } from "@/lib/permissions";
import { getCurrentUser } from "@/lib/session";

function initials(name: string) {
  const parts = name.trim().split(/\s+/).filter(Boolean);
  if (parts.length === 0) return "?";
  if (parts.length === 1) return parts[0].slice(0, 2).toUpperCase();
  return (parts[0][0] + parts[parts.length - 1][0]).toUpperCase();
}

export default async function DashboardPage() {
  const user = await getCurrentUser();
  if (!user) {
    redirect("/");
  }

  const firstName = user.name.trim().split(/\s+/)[0] || user.name;
  const memberSince = new Intl.DateTimeFormat("en-US", {
    dateStyle: "long",
  }).format(new Date(user.createdAt));

  return (
    <div className="grid gap-6">
      <div>
        <div className="mb-2 inline-flex items-center gap-1.5 rounded-full bg-emerald-500/10 px-2.5 py-1 text-xs font-medium text-emerald-700 dark:text-emerald-400">
          <CheckCircle2 className="size-3.5" aria-hidden="true" />
          Signed in
        </div>
        <h1 className="text-2xl font-semibold tracking-tight sm:text-3xl">
          Welcome back, {firstName}
        </h1>
        <p className="mt-1.5 text-sm text-muted-foreground">
          This page is protected on the server. Only a valid session cookie can see it.
        </p>
      </div>

      <div className="grid gap-6 lg:grid-cols-5">
        <Card className="lg:col-span-3">
          <CardHeader>
            <CardTitle>Account overview</CardTitle>
            <CardDescription>Details returned by the Go API for your session.</CardDescription>
          </CardHeader>
          <CardContent className="grid gap-4">
            <div className="flex items-center gap-3">
              <Avatar size="lg">
                <AvatarFallback className="bg-primary/10 text-sm font-medium text-primary">
                  {initials(user.name)}
                </AvatarFallback>
              </Avatar>
              <div className="min-w-0">
                <p className="truncate font-medium">{user.name}</p>
                <p className="truncate text-sm text-muted-foreground">{user.email}</p>
              </div>
            </div>
            <Separator />
            <dl className="grid gap-3 text-sm">
              <div className="flex items-center gap-2">
                <UserRound className="size-4 text-muted-foreground" aria-hidden="true" />
                <dt className="text-muted-foreground">User ID</dt>
                <dd className="ml-auto truncate font-mono text-xs">{user.id}</dd>
              </div>
              <div className="flex items-center gap-2">
                <Mail className="size-4 text-muted-foreground" aria-hidden="true" />
                <dt className="text-muted-foreground">Email</dt>
                <dd className="ml-auto truncate">{user.email}</dd>
              </div>
              <div className="flex items-center gap-2">
                <KeyRound className="size-4 text-muted-foreground" aria-hidden="true" />
                <dt className="text-muted-foreground">Member since</dt>
                <dd className="ml-auto">{memberSince}</dd>
              </div>
            </dl>
          </CardContent>
        </Card>

        <div className="grid gap-6 lg:col-span-2">
          <Card>
            <CardHeader>
              <CardTitle>Quick links</CardTitle>
              <CardDescription>Jump to your account, security and administration tools.</CardDescription>
            </CardHeader>
            <CardContent className="grid gap-2">
              {hasPermission(user, PERMISSIONS.USERS_VIEW) ? (
                <Link
                  href="/dashboard/users"
                  className="flex items-center justify-between rounded-lg border px-3 py-2.5 text-sm outline-none transition-colors hover:bg-muted focus-visible:ring-3 focus-visible:ring-ring/50"
                >
                  <span className="flex items-center gap-2">
                    <Users className="size-4 text-muted-foreground" aria-hidden="true" />
                    User management
                  </span>
                  <ArrowRight className="size-4 text-muted-foreground" aria-hidden="true" />
                </Link>
              ) : null}
              {hasPermission(user, PERMISSIONS.ROLES_VIEW) ? (
                <Link
                  href="/dashboard/roles"
                  className="flex items-center justify-between rounded-lg border px-3 py-2.5 text-sm outline-none transition-colors hover:bg-muted focus-visible:ring-3 focus-visible:ring-ring/50"
                >
                  <span className="flex items-center gap-2">
                    <Shield className="size-4 text-muted-foreground" aria-hidden="true" />
                    Role management
                  </span>
                  <ArrowRight className="size-4 text-muted-foreground" aria-hidden="true" />
                </Link>
              ) : null}
              <Link
                href="/dashboard/account"
                className="flex items-center justify-between rounded-lg border px-3 py-2.5 text-sm outline-none transition-colors hover:bg-muted focus-visible:ring-3 focus-visible:ring-ring/50"
              >
                <span className="flex items-center gap-2">
                  <UserRound className="size-4 text-muted-foreground" aria-hidden="true" />
                  Account details
                </span>
                <ArrowRight className="size-4 text-muted-foreground" aria-hidden="true" />
              </Link>
              <Link
                href="/dashboard/security"
                className="flex items-center justify-between rounded-lg border px-3 py-2.5 text-sm outline-none transition-colors hover:bg-muted focus-visible:ring-3 focus-visible:ring-ring/50"
              >
                <span className="flex items-center gap-2">
                  <ShieldCheck className="size-4 text-muted-foreground" aria-hidden="true" />
                  Session security
                </span>
                <ArrowRight className="size-4 text-muted-foreground" aria-hidden="true" />
              </Link>
            </CardContent>
          </Card>

          <Card size="sm">
            <CardContent className="flex gap-3 text-sm text-muted-foreground">
              <ShieldCheck className="mt-0.5 size-4 shrink-0 text-foreground" aria-hidden="true" />
              <p>
                Your session travels in an <span className="font-medium text-foreground">httpOnly</span>{" "}
                JWT cookie. The sidebar and topbar stay fixed while this panel scrolls.
              </p>
            </CardContent>
          </Card>
        </div>
      </div>
    </div>
  );
}
