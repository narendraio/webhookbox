"use client";

import { Button, FieldError, Form, InputGroup, Label, TextField } from "@heroui/react";
import { ArrowRight, CircleAlert, Eye, EyeOff, Lock, Mail, User } from "lucide-react";
import Link from "next/link";
import { useRouter, useSearchParams } from "next/navigation";
import { useState } from "react";
import { errorMessage } from "@/lib/api";
import { useSession } from "@/stores/session";

export function AuthForm({ mode }: { mode: "login" | "register" }) {
  const router = useRouter();
  const params = useSearchParams();
  const login = useSession((s) => s.login);
  const register = useSession((s) => s.register);
  const [error, setError] = useState<string | null>(null);
  const [pending, setPending] = useState(false);
  const [showPassword, setShowPassword] = useState(false);
  const [password, setPassword] = useState("");

  const isLogin = mode === "login";

  async function onSubmit(e: React.FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const data = new FormData(e.currentTarget);
    const email = String(data.get("email") ?? "");
    const password = String(data.get("password") ?? "");
    setPending(true);
    setError(null);
    try {
      if (isLogin) await login(email, password);
      else await register(email, password, String(data.get("name") ?? ""));
      const next = params.get("next");
      router.replace(next && next.startsWith("/") && !next.startsWith("//") ? next : "/");
    } catch (err) {
      setError(errorMessage(err));
      setPending(false);
    }
  }

  return (
    <div className="rounded-2xl border border-border bg-surface/80 p-8 shadow-[0_24px_60px_-32px_rgb(0_0_0/0.22)] dark:shadow-[0_24px_80px_-24px_rgb(0_0_0/0.5)] backdrop-blur-xl sm:p-10">
      <div className="flex flex-col items-center text-center">
        <LogoMark />
        <h1 className="mt-6 text-[22px] font-semibold tracking-tight">
          {isLogin ? "Welcome back" : "Create your account"}
        </h1>
        <p className="mt-1.5 text-sm text-muted">
          {isLogin ? "Sign in to WebhookBox to continue" : "Start capturing webhooks in under a minute"}
        </p>
      </div>

      <Form className="mt-8 flex flex-col gap-4" onSubmit={onSubmit}>
        {error && (
          <div
            role="alert"
            className="flex items-center gap-2.5 rounded-lg border border-danger/30 bg-danger/10 px-3.5 py-2.5 text-sm text-danger"
          >
            <CircleAlert className="size-4 shrink-0" />
            {error}
          </div>
        )}

        {!isLogin && (
          <TextField name="name" maxLength={100}>
            <Label>Name</Label>
            <InputGroup>
              <InputGroup.Prefix>
                <User className="size-4 text-muted" strokeWidth={1.75} />
              </InputGroup.Prefix>
              <InputGroup.Input placeholder="Ada Lovelace" autoComplete="name" />
            </InputGroup>
          </TextField>
        )}

        <TextField name="email" type="email" isRequired maxLength={254}>
          <Label>Email</Label>
          <InputGroup>
            <InputGroup.Prefix>
              <Mail className="size-4 text-muted" strokeWidth={1.75} />
            </InputGroup.Prefix>
            <InputGroup.Input placeholder="you@company.com" autoComplete="email" autoFocus />
          </InputGroup>
          <FieldError />
        </TextField>

        <TextField
          name="password"
          type={showPassword ? "text" : "password"}
          isRequired
          minLength={isLogin ? undefined : 8}
          maxLength={72}
          value={password}
          onChange={setPassword}
        >
          <Label>Password</Label>
          <InputGroup>
            <InputGroup.Prefix>
              <Lock className="size-4 text-muted" strokeWidth={1.75} />
            </InputGroup.Prefix>
            <InputGroup.Input
              placeholder={isLogin ? "Your password" : "At least 8 characters"}
              autoComplete={isLogin ? "current-password" : "new-password"}
            />
            <InputGroup.Suffix className="pe-1">
              <Button
                isIconOnly
                size="sm"
                variant="ghost"
                aria-label={showPassword ? "Hide password" : "Show password"}
                onPress={() => setShowPassword((v) => !v)}
              >
                {showPassword ? <EyeOff className="size-4" /> : <Eye className="size-4" />}
              </Button>
            </InputGroup.Suffix>
          </InputGroup>
          <FieldError />
          {!isLogin && password && <PasswordStrength password={password} />}
        </TextField>

        <Button type="submit" size="lg" fullWidth isPending={pending} className="mt-2 font-semibold">
          {isLogin ? "Sign in" : "Create account"}
          {!pending && <ArrowRight className="size-4" />}
        </Button>
      </Form>

      <p className="mt-7 text-center text-sm text-muted">
        {isLogin ? "Don't have an account? " : "Already have an account? "}
        <Link
          className="font-medium text-foreground underline decoration-border underline-offset-4 transition-colors hover:decoration-accent"
          href={isLogin ? "/register" : "/login"}
        >
          {isLogin ? "Sign up" : "Sign in"}
        </Link>
      </p>
    </div>
  );
}

const LEVELS = [
  { label: "Too short", bar: "bg-danger", text: "text-danger" },
  { label: "Weak", bar: "bg-danger", text: "text-danger" },
  { label: "Fair", bar: "bg-warning", text: "text-warning" },
  { label: "Good", bar: "bg-success", text: "text-success" },
  { label: "Strong", bar: "bg-success", text: "text-success" },
];

/** Rough strength score 0–4 from length and character variety. */
function scorePassword(pw: string): number {
  if (pw.length < 8) return 0;
  const variety = [/[a-z]/, /[A-Z]/, /\d/, /[^A-Za-z0-9]/].filter((r) => r.test(pw)).length;
  let score = 1;
  if (pw.length >= 12) score++;
  if (variety >= 3) score++;
  if (pw.length >= 16 || (pw.length >= 12 && variety === 4)) score++;
  return Math.min(score, 4);
}

function PasswordStrength({ password }: { password: string }) {
  const score = scorePassword(password);
  const level = LEVELS[score];
  return (
    <div className="mt-2 flex items-center gap-3" aria-live="polite">
      <div className="grid flex-1 grid-cols-4 gap-1">
        {[1, 2, 3, 4].map((i) => (
          <span
            key={i}
            className={`h-1 rounded-full transition-colors ${i <= Math.max(score, 1) ? level.bar : "bg-surface-tertiary"}`}
          />
        ))}
      </div>
      <span className={`w-16 text-right text-xs ${level.text}`}>{level.label}</span>
    </div>
  );
}

function LogoMark() {
  return (
    <span className="relative grid size-12 place-items-center rounded-xl border border-border bg-background shadow-[inset_0_1px_0_0_rgb(255_255_255/0.06)]">
      <svg viewBox="0 0 16 16" className="size-5" fill="none" aria-hidden>
        <path d="M2.5 4.5h7M2.5 8h11M2.5 11.5h5" stroke="currentColor" strokeWidth="1.6" strokeLinecap="round" />
      </svg>
      <span className="absolute -right-1 -top-1 size-3 rounded-full bg-accent ring-[3px] ring-surface" />
      <span className="sr-only">WebhookBox</span>
    </span>
  );
}
