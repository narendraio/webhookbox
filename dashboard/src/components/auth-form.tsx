"use client";

import { Alert, Button, FieldError, Form, Input, Label, TextField } from "@heroui/react";
import { ArrowRight } from "lucide-react";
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
    <div>
      <h2 className="text-2xl font-semibold tracking-tight">{isLogin ? "Sign in" : "Create an account"}</h2>
      <p className="mt-1.5 text-sm text-muted">
        {isLogin ? "Welcome back. Pick up where your webhooks left off." : "Your first endpoint is a minute away."}
      </p>

      <Form className="mt-8 flex flex-col gap-5" onSubmit={onSubmit}>
        {error && (
          <Alert status="danger">
            <Alert.Indicator />
            <Alert.Content>
              <Alert.Description>{error}</Alert.Description>
            </Alert.Content>
          </Alert>
        )}
        {!isLogin && (
          <TextField name="name" maxLength={100}>
            <Label>Name</Label>
            <Input placeholder="Ada Lovelace" autoComplete="name" />
          </TextField>
        )}
        <TextField name="email" type="email" isRequired maxLength={254}>
          <Label>Email</Label>
          <Input placeholder="you@company.com" autoComplete="email" />
          <FieldError />
        </TextField>
        <TextField name="password" type="password" isRequired minLength={isLogin ? undefined : 8} maxLength={72}>
          <Label>Password</Label>
          <Input
            placeholder={isLogin ? "••••••••" : "At least 8 characters"}
            autoComplete={isLogin ? "current-password" : "new-password"}
          />
          <FieldError />
        </TextField>
        <Button type="submit" fullWidth isPending={pending} className="mt-1">
          {isLogin ? "Sign in" : "Create account"}
          {!pending && <ArrowRight className="size-4" />}
        </Button>
      </Form>

      <p className="mt-8 border-t border-border pt-6 text-sm text-muted">
        {isLogin ? "New to WebhookBox? " : "Already have an account? "}
        <Link className="font-medium text-foreground underline-offset-4 hover:underline" href={isLogin ? "/register" : "/login"}>
          {isLogin ? "Create an account" : "Sign in"}
        </Link>
      </p>
    </div>
  );
}
