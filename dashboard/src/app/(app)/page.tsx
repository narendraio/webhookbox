"use client";

import { Card } from "@heroui/react";
import { KeyRound, Send, Webhook } from "lucide-react";
import Link from "next/link";
import { PageHeader } from "@/components/ui";
import { useCurrentProject, useSession } from "@/stores/session";

const STEPS = [
  {
    icon: Webhook,
    title: "Create an endpoint",
    body: "Get a unique, unguessable URL that captures every request sent to it.",
    href: "/endpoints",
  },
  {
    icon: Send,
    title: "Send a webhook",
    body: "Point Stripe, GitHub or any service at the URL, or use cURL.",
    href: "/endpoints",
  },
  {
    icon: KeyRound,
    title: "Automate with an API key",
    body: "Create a project API key to manage endpoints and events from scripts and CI.",
    href: "/settings",
  },
];

export default function OverviewPage() {
  const user = useSession((s) => s.user);
  const project = useCurrentProject();

  return (
    <>
      <PageHeader
        title={`Welcome${user?.name ? `, ${user.name.split(" ")[0]}` : ""}`}
        description={project ? `Project: ${project.name}` : undefined}
      />
      <section aria-labelledby="getting-started">
        <h2 id="getting-started" className="mb-3 text-sm font-medium text-muted">
          Getting started
        </h2>
        <div className="grid gap-4 md:grid-cols-3">
          {STEPS.map(({ icon: Icon, title, body, href }, i) => (
            <Link key={title} href={href} className="group">
              <Card className="h-full transition-colors group-hover:bg-surface-secondary">
                <Card.Header>
                  <div className="mb-2 flex items-center gap-2 text-muted">
                    <Icon className="size-4 text-accent" aria-hidden />
                    <span className="text-xs">Step {i + 1}</span>
                  </div>
                  <Card.Title>{title}</Card.Title>
                  <Card.Description>{body}</Card.Description>
                </Card.Header>
              </Card>
            </Link>
          ))}
        </div>
      </section>
    </>
  );
}
