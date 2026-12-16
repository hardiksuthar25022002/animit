"use client";

import { useState } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import {
  ArrowLeft,
  CheckCircle2,
  CircleAlert,
  LoaderCircle,
  LockKeyhole,
  Mail,
  ShieldCheck,
} from "lucide-react";

import { Alert, AlertDescription } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { ApiError, forgotPassword, resetPassword } from "@/lib/api";

const EMAIL_PATTERN = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;

function errorMessage(error: unknown, fallback: string) {
  return error instanceof ApiError ? error.message : fallback;
}

export function ForgotPasswordForm() {
  const router = useRouter();
  const [step, setStep] = useState<"request" | "verify" | "done">("request");
  const [email, setEmail] = useState("");
  const [otp, setOtp] = useState("");
  const [newPassword, setNewPassword] = useState("");
  const [confirmPassword, setConfirmPassword] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [notice, setNotice] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);

  async function handleRequest(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (loading) return;
    const normalizedEmail = email.trim().toLowerCase();
    if (!EMAIL_PATTERN.test(normalizedEmail)) {
      setError("Enter a valid email address.");
      return;
    }
    setError(null);
    setNotice(null);
    setLoading(true);
    try {
      const message = await forgotPassword(normalizedEmail);
      setEmail(normalizedEmail);
      setNotice(message);
      setStep("verify");
    } catch (err) {
      setError(errorMessage(err, "Unable to send a verification code. Please try again."));
    } finally {
      setLoading(false);
    }
  }

  async function handleReset(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (loading) return;
    if (!/^\d{6}$/.test(otp.trim())) {
      setError("Enter the 6-digit verification code.");
      return;
    }
    if (newPassword.length < 8) {
      setError("Password must be at least 8 characters.");
      return;
    }
    if (newPassword !== confirmPassword) {
      setError("Passwords do not match.");
      return;
    }
    setError(null);
    setLoading(true);
    try {
      await resetPassword({ email, otp: otp.trim(), newPassword });
      setStep("done");
    } catch (err) {
      setError(errorMessage(err, "Unable to reset your password. Please try again."));
    } finally {
      setLoading(false);
    }
  }

  async function handleResend() {
    if (loading) return;
    setError(null);
    setLoading(true);
    try {
      const message = await forgotPassword(email);
      setNotice(message);
    } catch (err) {
      setError(errorMessage(err, "Unable to resend the code. Please try again."));
    } finally {
      setLoading(false);
    }
  }

  if (step === "done") {
    return (
      <div className="grid gap-5">
        <Alert>
          <CheckCircle2 aria-hidden="true" />
          <AlertDescription>
            Your password has been reset. You can now sign in with your new password.
          </AlertDescription>
        </Alert>
        <Button size="lg" className="h-10 w-full" onClick={() => router.replace("/")}>
          Back to sign in
        </Button>
      </div>
    );
  }

  if (step === "verify") {
    return (
      <form onSubmit={handleReset} noValidate className="grid gap-5">
        {notice ? (
          <Alert>
            <ShieldCheck aria-hidden="true" />
            <AlertDescription>{notice}</AlertDescription>
          </Alert>
        ) : null}
        {error ? (
          <Alert variant="destructive" role="alert">
            <CircleAlert aria-hidden="true" />
            <AlertDescription>{error}</AlertDescription>
          </Alert>
        ) : null}

        <p className="text-sm text-muted-foreground">
          Enter the code sent to <span className="font-medium text-foreground">{email}</span> and
          choose a new password.
        </p>

        <div className="grid gap-2">
          <Label htmlFor="otp">Verification code</Label>
          <Input
            id="otp"
            name="otp"
            inputMode="numeric"
            autoComplete="one-time-code"
            maxLength={6}
            placeholder="6-digit code"
            value={otp}
            onChange={(event) => setOtp(event.target.value.replace(/\D/g, ""))}
            disabled={loading}
            className="h-10 text-center font-mono text-lg tracking-[0.4em]"
            required
          />
        </div>

        <div className="grid gap-2">
          <Label htmlFor="new-password">New password</Label>
          <div className="relative">
            <LockKeyhole
              className="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-muted-foreground"
              aria-hidden="true"
            />
            <Input
              id="new-password"
              type="password"
              autoComplete="new-password"
              placeholder="At least 8 characters"
              value={newPassword}
              onChange={(event) => setNewPassword(event.target.value)}
              disabled={loading}
              className="h-10 pl-9"
              required
            />
          </div>
        </div>

        <div className="grid gap-2">
          <Label htmlFor="confirm-password">Confirm new password</Label>
          <div className="relative">
            <LockKeyhole
              className="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-muted-foreground"
              aria-hidden="true"
            />
            <Input
              id="confirm-password"
              type="password"
              autoComplete="new-password"
              placeholder="Re-enter your new password"
              value={confirmPassword}
              onChange={(event) => setConfirmPassword(event.target.value)}
              disabled={loading}
              className="h-10 pl-9"
              required
            />
          </div>
        </div>

        <Button type="submit" size="lg" className="h-10 w-full" disabled={loading}>
          {loading ? (
            <>
              <LoaderCircle className="animate-spin" aria-hidden="true" />
              Resetting…
            </>
          ) : (
            "Reset password"
          )}
        </Button>

        <div className="flex items-center justify-between gap-2 text-xs">
          <button
            type="button"
            onClick={() => {
              setStep("request");
              setError(null);
              setNotice(null);
              setOtp("");
              setNewPassword("");
              setConfirmPassword("");
            }}
            disabled={loading}
            className="inline-flex items-center gap-1 text-muted-foreground hover:text-foreground disabled:opacity-50"
          >
            <ArrowLeft className="size-3.5" aria-hidden="true" />
            Change email
          </button>
          <button
            type="button"
            onClick={() => void handleResend()}
            disabled={loading}
            className="font-medium text-primary underline-offset-4 hover:underline disabled:opacity-50"
          >
            Resend code
          </button>
        </div>
      </form>
    );
  }

  return (
    <form onSubmit={handleRequest} noValidate className="grid gap-5">
      {error ? (
        <Alert variant="destructive" role="alert">
          <CircleAlert aria-hidden="true" />
          <AlertDescription>{error}</AlertDescription>
        </Alert>
      ) : null}

      <p className="text-sm text-muted-foreground">
        Enter your email address and we&apos;ll send you a 6-digit verification code to reset your
        password.
      </p>

      <div className="grid gap-2">
        <Label htmlFor="email">Email</Label>
        <div className="relative">
          <Mail
            className="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-muted-foreground"
            aria-hidden="true"
          />
          <Input
            id="email"
            name="email"
            type="email"
            inputMode="email"
            autoComplete="email"
            autoCapitalize="none"
            spellCheck={false}
            placeholder="you@example.com"
            value={email}
            onChange={(event) => setEmail(event.target.value)}
            disabled={loading}
            className="h-10 pl-9"
            required
          />
        </div>
      </div>

      <Button type="submit" size="lg" className="h-10 w-full" disabled={loading}>
        {loading ? (
          <>
            <LoaderCircle className="animate-spin" aria-hidden="true" />
            Sending code…
          </>
        ) : (
          "Send verification code"
        )}
      </Button>

      <Link
        href="/"
        className="inline-flex items-center justify-center gap-1.5 text-xs text-muted-foreground hover:text-foreground"
      >
        <ArrowLeft className="size-3.5" aria-hidden="true" />
        Back to sign in
      </Link>
    </form>
  );
}
