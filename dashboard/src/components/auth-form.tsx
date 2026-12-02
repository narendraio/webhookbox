"use client";

import { Alert, Button, Card, FieldError, Form, Input, Label, TextField } from "@heroui/react";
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
    <Card className="p-6">
      <Card.Header>
        <Card.Title className="text-xl">{isLogin ? "Sign in" : "Create your account"}</Card.Title>
        <Card.Description>
          {isLogin ? "Welcome back. Sign in to inspect your webhooks." : "Start capturing webhooks in seconds."}
        </Card.Description>
      </Card.Header>
      <Card.Content>
        <Form className="flex flex-col gap-4" onSubmit={onSubmit}>
          {error && (
            <Alert status="danger">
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
            <Input placeholder="you@example.com" autoComplete="email" />
            <FieldError />
          </TextField>
          <TextField
            name="password"
            type="password"
            isRequired
            minLength={isLogin ? undefined : 8}
            maxLength={72}
          >
            <Label>Password</Label>
            <Input
              placeholder={isLogin ? "Your password" : "At least 8 characters"}
              autoComplete={isLogin ? "current-password" : "new-password"}
            />
            <FieldError />
          </TextField>
          <Button type="submit" fullWidth isPending={pending}>
            {isLogin ? "Sign in" : "Create account"}
          </Button>
        </Form>
      </Card.Content>
      <Card.Footer className="justify-center text-sm text-muted">
        {isLogin ? (
          <span>
            No account?{" "}
            <Link className="text-accent hover:underline" href="/register">
              Create one
            </Link>
          </span>
        ) : (
          <span>
            Already registered?{" "}
            <Link className="text-accent hover:underline" href="/login">
              Sign in
            </Link>
          </span>
        )}
      </Card.Footer>
    </Card>
  );
}
