import { redirect } from "next/navigation";
import { ShieldCheck } from "lucide-react";

import { BrandMark } from "@/components/brand-mark";
import { ChangePasswordForm } from "@/components/change-password-form";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import { getCurrentUser } from "@/lib/session";

export default async function ChangePasswordPage() {
  const user = await getCurrentUser();
  if (!user) {
    redirect("/");
  }
  if (!user.mustChangePassword) {
    redirect("/dashboard");
  }

  return (
    <main className="relative flex flex-1 items-center justify-center overflow-hidden bg-zinc-50 px-4 py-12 dark:bg-zinc-950">
      <div
        aria-hidden="true"
        className="pointer-events-none absolute -top-32 -left-24 size-96 rounded-full bg-primary/10 blur-3xl dark:bg-primary/15"
      />
      <div
        aria-hidden="true"
        className="pointer-events-none absolute -right-24 -bottom-32 size-96 rounded-full bg-zinc-400/20 blur-3xl dark:bg-zinc-600/20"
      />

      <div className="relative w-full max-w-sm">
        <div className="mb-7 flex flex-col items-center gap-2 text-center">
          <BrandMark className="mb-1" />
          <h1 className="sr-only">Change your temporary password</h1>
        </div>

        <Card className="shadow-xl shadow-zinc-950/5 ring-1 ring-foreground/10 dark:shadow-black/40">
          <CardHeader>
            <CardTitle className="text-xl font-semibold tracking-tight">
              Change your password
            </CardTitle>
            <CardDescription>
              Set a permanent password for <span className="font-medium text-foreground">{user.email}</span>.
            </CardDescription>
          </CardHeader>
          <CardContent>
            <ChangePasswordForm />
          </CardContent>
        </Card>

        <p className="mt-6 flex items-center justify-center gap-1.5 text-xs text-muted-foreground">
          <ShieldCheck className="size-3.5" aria-hidden="true" />
          You must do this before using the dashboard
        </p>
      </div>
    </main>
  );
}
