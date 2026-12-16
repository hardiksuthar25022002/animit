import { redirect } from "next/navigation";

import { AppShell } from "@/components/app-shell";
import { getCurrentUser } from "@/lib/session";

export default async function AppLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  const user = await getCurrentUser();
  if (!user) {
    redirect("/");
  }
  if (user.mustChangePassword) {
    redirect("/change-password");
  }

  return <AppShell user={user}>{children}</AppShell>;
}
