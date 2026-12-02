"use client";

import { Button, Form, Tooltip } from "@heroui/react";
import { Check, Copy } from "lucide-react";
import { useState } from "react";

export function PageHeader({
  eyebrow,
  title,
  description,
  actions,
}: {
  eyebrow?: string;
  title: string;
  description?: React.ReactNode;
  actions?: React.ReactNode;
}) {
  return (
    <div className="mb-8 flex flex-col gap-4 sm:flex-row sm:items-end sm:justify-between">
      <div>
        {eyebrow && (
          <p className="mb-2 font-mono text-[11px] uppercase tracking-[0.16em] text-accent">{eyebrow}</p>
        )}
        <h1 className="text-[28px] font-semibold leading-tight tracking-tight">{title}</h1>
        {description && <p className="mt-1.5 max-w-2xl text-sm text-muted">{description}</p>}
      </div>
      {actions && <div className="flex items-center gap-2">{actions}</div>}
    </div>
  );
}

/**
 * A settings-style panel: title and description on top, content in the middle,
 * and a footer bar holding a hint on the left and the primary action on the right.
 * When onSubmit is given the whole panel is a form.
 */
export function Section({
  title,
  description,
  children,
  hint,
  action,
  onSubmit,
  tone = "default",
}: {
  title: string;
  description?: React.ReactNode;
  children?: React.ReactNode;
  hint?: React.ReactNode;
  action?: React.ReactNode;
  onSubmit?: (e: React.FormEvent<HTMLFormElement>) => void;
  tone?: "default" | "danger";
}) {
  const body = (
    <>
      <div className="p-5 sm:p-6">
        <h2 className="text-base font-semibold">{title}</h2>
        {description && <p className="mt-1 text-sm text-muted">{description}</p>}
        {children && <div className="mt-5">{children}</div>}
      </div>
      {(hint || action) && (
        <div
          className={`flex min-h-12 flex-wrap items-center justify-between gap-3 border-t px-5 py-2.5 sm:px-6 ${
            tone === "danger" ? "border-danger/30 bg-danger/5" : "border-border bg-surface-secondary/50"
          }`}
        >
          <div className="text-[13px] text-muted">{hint}</div>
          {action}
        </div>
      )}
    </>
  );
  const className = `overflow-hidden rounded-lg border bg-surface ${tone === "danger" ? "border-danger/40" : "border-border"}`;
  return onSubmit ? (
    <Form className={className} onSubmit={onSubmit}>
      {body}
    </Form>
  ) : (
    <section className={className}>{body}</section>
  );
}

export function EmptyState({
  icon,
  title,
  description,
  action,
}: {
  icon?: React.ReactNode;
  title: string;
  description?: React.ReactNode;
  action?: React.ReactNode;
}) {
  return (
    <div className="dot-grid flex flex-col items-center justify-center rounded-lg border border-dashed border-border px-6 py-16 text-center">
      {icon && (
        <div className="mb-4 grid size-11 place-items-center rounded-lg border border-border bg-surface text-muted">
          {icon}
        </div>
      )}
      <p className="font-medium">{title}</p>
      {description && <p className="mt-1 max-w-sm text-sm text-muted">{description}</p>}
      {action && <div className="mt-6">{action}</div>}
    </div>
  );
}

export function CopyButton({ value, label = "Copy" }: { value: string; label?: string }) {
  const [copied, setCopied] = useState(false);
  return (
    <Tooltip delay={300}>
      <Button
        isIconOnly
        size="sm"
        variant="ghost"
        aria-label={label}
        onPress={async () => {
          await navigator.clipboard.writeText(value);
          setCopied(true);
          setTimeout(() => setCopied(false), 1500);
        }}
      >
        {copied ? <Check className="size-4 text-success" /> : <Copy className="size-3.5" />}
      </Button>
      <Tooltip.Content>{copied ? "Copied" : label}</Tooltip.Content>
    </Tooltip>
  );
}

export function formatDate(iso: string | null | undefined): string {
  if (!iso) return "—";
  return new Date(iso).toLocaleString(undefined, {
    year: "numeric",
    month: "short",
    day: "numeric",
    hour: "2-digit",
    minute: "2-digit",
  });
}
