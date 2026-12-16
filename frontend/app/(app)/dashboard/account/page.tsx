import { redirect } from "next/navigation";
import { CalendarDays, Fingerprint, Mail, Shield, UserRound } from "lucide-react";

import { Avatar, AvatarFallback } from "@/components/ui/avatar";
import { Badge } from "@/components/ui/badge";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import { Separator } from "@/components/ui/separator";
import { getCurrentUser } from "@/lib/session";

function initials(name: string) {
  const parts = name.trim().split(/\s+/).filter(Boolean);
  if (parts.length === 0) return "?";
  if (parts.length === 1) return parts[0].slice(0, 2).toUpperCase();
  return (parts[0][0] + parts[parts.length - 1][0]).toUpperCase();
}

export default async function AccountPage() {
  const user = await getCurrentUser();
  if (!user) {
    redirect("/");
  }

  const memberSince = new Intl.DateTimeFormat("en-US", {
    dateStyle: "long",
  }).format(new Date(user.createdAt));

  return (
    <div className="grid gap-6">
      <div>
        <h1 className="text-2xl font-semibold tracking-tight">Account</h1>
        <p className="mt-1.5 text-sm text-muted-foreground">
          Your profile is managed by an administrator from User management.
        </p>
      </div>

      <Card>
        <CardHeader>
          <CardTitle>Profile</CardTitle>
          <CardDescription>
            Administrators can update your profile from User management. There is no public registration page.
          </CardDescription>
        </CardHeader>
        <CardContent className="grid gap-6">
          <div className="flex items-center gap-4">
            <Avatar size="lg" className="size-12">
              <AvatarFallback className="bg-primary/10 text-base font-medium text-primary">
                {initials(user.name)}
              </AvatarFallback>
            </Avatar>
            <div className="min-w-0">
              <p className="truncate font-medium">{user.name}</p>
              <p className="truncate text-sm text-muted-foreground">{user.email}</p>
            </div>
          </div>
          <Separator />
          <dl className="grid gap-4 text-sm sm:grid-cols-2">
            <div className="rounded-lg border p-4">
              <dt className="mb-1 flex items-center gap-2 text-xs font-medium tracking-wide text-muted-foreground uppercase">
                <UserRound className="size-3.5" aria-hidden="true" />
                Full name
              </dt>
              <dd className="font-medium">{user.name}</dd>
            </div>
            <div className="rounded-lg border p-4">
              <dt className="mb-1 flex items-center gap-2 text-xs font-medium tracking-wide text-muted-foreground uppercase">
                <Mail className="size-3.5" aria-hidden="true" />
                Email address
              </dt>
              <dd className="truncate font-medium">{user.email}</dd>
            </div>
            <div className="rounded-lg border p-4">
              <dt className="mb-1 flex items-center gap-2 text-xs font-medium tracking-wide text-muted-foreground uppercase">
                <Fingerprint className="size-3.5" aria-hidden="true" />
                User ID
              </dt>
              <dd className="font-mono text-xs break-all">{user.id}</dd>
            </div>
            <div className="rounded-lg border p-4">
              <dt className="mb-1 flex items-center gap-2 text-xs font-medium tracking-wide text-muted-foreground uppercase">
                <CalendarDays className="size-3.5" aria-hidden="true" />
                Member since
              </dt>
              <dd className="font-medium">{memberSince}</dd>
            </div>
            <div className="rounded-lg border p-4">
              <dt className="mb-1 flex items-center gap-2 text-xs font-medium tracking-wide text-muted-foreground uppercase">
                <Shield className="size-3.5" aria-hidden="true" />
                Role
              </dt>
              <dd className="font-medium">
                <Badge variant="outline">{user.role.name}</Badge>
              </dd>
            </div>
          </dl>
        </CardContent>
      </Card>
    </div>
  );
}
