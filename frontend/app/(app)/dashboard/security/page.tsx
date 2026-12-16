import { redirect } from "next/navigation";
import { CheckCircle2, Cookie, KeyRound, LockKeyhole, ShieldCheck } from "lucide-react";

import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import { getCurrentUser } from "@/lib/session";

const SECURITY_POINTS = [
  {
    icon: LockKeyhole,
    title: "Password storage",
    body: "Passwords are hashed with bcrypt before being stored in PostgreSQL. The API never stores or returns plaintext passwords.",
  },
  {
    icon: KeyRound,
    title: "Signed session token",
    body: "After sign-in, the API issues an HS256 JWT containing your user ID, email, issuer and expiry. Tokens are verified on every authenticated request.",
  },
  {
    icon: Cookie,
    title: "httpOnly cookie",
    body: "The JWT lives in an httpOnly, SameSite=Lax cookie, so client-side JavaScript cannot read it. Choosing “Keep me signed in” extends the session to 30 days.",
  },
  {
    icon: ShieldCheck,
    title: "Brute-force protection",
    body: "Login attempts are rate limited to 10 per minute per IP. Unknown email addresses still run a dummy bcrypt comparison to reduce timing leaks.",
  },
];

export default async function SecurityPage() {
  const user = await getCurrentUser();
  if (!user) {
    redirect("/");
  }

  return (
    <div className="grid gap-6">
      <div>
        <div className="mb-2 inline-flex items-center gap-1.5 rounded-full bg-emerald-500/10 px-2.5 py-1 text-xs font-medium text-emerald-700 dark:text-emerald-400">
          <CheckCircle2 className="size-3.5" aria-hidden="true" />
          Session active
        </div>
        <h1 className="text-2xl font-semibold tracking-tight">Security</h1>
        <p className="mt-1.5 text-sm text-muted-foreground">
          How your session for <span className="font-medium text-foreground">{user.email}</span> is
          protected end to end.
        </p>
      </div>

      <div className="grid gap-4 md:grid-cols-2">
        {SECURITY_POINTS.map((point) => {
          const Icon = point.icon;
          return (
            <Card key={point.title}>
              <CardHeader>
                <div className="mb-1 flex size-9 items-center justify-center rounded-lg bg-primary/10 text-primary">
                  <Icon className="size-4" aria-hidden="true" />
                </div>
                <CardTitle>{point.title}</CardTitle>
              </CardHeader>
              <CardContent>
                <p className="text-sm leading-relaxed text-muted-foreground">{point.body}</p>
              </CardContent>
            </Card>
          );
        })}
      </div>

      <Card size="sm">
        <CardContent className="flex gap-3 text-sm text-muted-foreground">
          <ShieldCheck className="mt-0.5 size-4 shrink-0 text-foreground" aria-hidden="true" />
          <p>
            Next.js proxies <code className="rounded bg-muted px-1 py-0.5 font-mono text-xs">/api/*</code>{" "}
            to the Go/Gin backend on the same origin, so cookies work without cross-site configuration.
            Sign out from the menu in the topbar to revoke this browser session.
          </p>
        </CardContent>
      </Card>
    </div>
  );
}
