"use client";

import { Button, Input, Label, NumberField, TextField, toast } from "@heroui/react";
import { useEffect, useState } from "react";
import { ApiKeysSection } from "@/components/settings/api-keys-section";
import { MembersSection } from "@/components/team/members-section";
import { CopyButton, PageHeader, Section } from "@/components/ui";
import { api, errorMessage } from "@/lib/api";
import type { Project, ProjectSettings } from "@/lib/types";
import { useCan, useCurrentProject, useSession } from "@/stores/session";

export default function SettingsPage() {
  const project = useCurrentProject();
  const isOwner = useCan("owner");
  if (!project) return null;

  return (
    <>
      <PageHeader
        eyebrow="Configure"
        title="Settings"
        description="Manage the current project, data retention and API access."
      />
      <div className="flex flex-col gap-6">
        {!isOwner && (
          <p className="rounded-md border border-border bg-surface px-4 py-3 text-sm text-muted">
            You are a <span className="text-foreground">{project.role}</span> in this project. Only owners can change its
            settings, API keys and members.
          </p>
        )}
        {isOwner && <ProjectSection key={`p-${project.id}`} project={project} />}
        {isOwner && <RetentionSection key={`r-${project.id}`} projectId={project.id} />}
        <MembersSection key={`m-${project.id}`} projectId={project.id} isOwner={isOwner} />
        {isOwner && <ApiKeysSection key={`k-${project.id}`} projectId={project.id} />}
        <NewProjectSection />
      </div>
    </>
  );
}

function ProjectSection({ project }: { project: Project }) {
  const upsertProject = useSession((s) => s.upsertProject);
  const [name, setName] = useState(project.name);
  const [pending, setPending] = useState(false);

  return (
    <Section
      title="Project name"
      description="Projects group endpoints, events, replays and API keys."
      onSubmit={async (e) => {
        e.preventDefault();
        setPending(true);
        try {
          upsertProject(await api<Project>(`/projects/${project.id}`, { method: "PATCH", body: { name } }));
          toast.success("Project renamed");
        } catch (err) {
          toast.danger(errorMessage(err));
        } finally {
          setPending(false);
        }
      }}
      hint={
        <span className="flex items-center gap-1">
          ID <code className="text-xs text-foreground">{project.id}</code>
          <CopyButton value={project.id} label="Copy project ID" />
        </span>
      }
      action={
        <Button type="submit" size="sm" isPending={pending} isDisabled={!name.trim() || name.trim() === project.name}>
          Save
        </Button>
      }
    >
      <TextField className="max-w-sm" aria-label="Project name" value={name} onChange={setName} isRequired maxLength={100}>
        <Input />
      </TextField>
    </Section>
  );
}

function RetentionSection({ projectId }: { projectId: string }) {
  const [settings, setSettings] = useState<ProjectSettings | null>(null);
  const [days, setDays] = useState<number>(7);
  const [pending, setPending] = useState(false);

  useEffect(() => {
    api<ProjectSettings>(`/projects/${projectId}/settings`)
      .then((s) => {
        setSettings(s);
        setDays(s.retention_days);
      })
      .catch((err) => toast.danger(errorMessage(err)));
  }, [projectId]);

  return (
    <Section
      title="Data retention"
      description="Captured events older than this are deleted automatically."
      onSubmit={async (e) => {
        e.preventDefault();
        setPending(true);
        try {
          const s = await api<ProjectSettings>(`/projects/${projectId}/settings`, {
            method: "PUT",
            body: { retention_days: days },
          });
          setSettings(s);
          toast.success("Retention updated");
        } catch (err) {
          toast.danger(errorMessage(err));
        } finally {
          setPending(false);
        }
      }}
      hint="Between 1 and 365 days."
      action={
        <Button
          type="submit"
          size="sm"
          isPending={pending}
          isDisabled={!settings || days === settings.retention_days || Number.isNaN(days)}
        >
          Save
        </Button>
      }
    >
      <NumberField
        className="w-44"
        aria-label="Retention in days"
        minValue={1}
        maxValue={365}
        value={days}
        onChange={setDays}
        isDisabled={!settings}
      >
        <NumberField.Group>
          <NumberField.DecrementButton />
          <NumberField.Input />
          <NumberField.IncrementButton />
        </NumberField.Group>
      </NumberField>
    </Section>
  );
}

function NewProjectSection() {
  const upsertProject = useSession((s) => s.upsertProject);
  const setCurrentProject = useSession((s) => s.setCurrentProject);
  const [name, setName] = useState("");
  const [pending, setPending] = useState(false);

  return (
    <Section
      title="New project"
      description="Keep integrations separate, for example one project per app or environment."
      onSubmit={async (e) => {
        e.preventDefault();
        setPending(true);
        try {
          const p = await api<Project>("/projects", { method: "POST", body: { name } });
          upsertProject(p);
          setCurrentProject(p.id);
          setName("");
          toast.success(`Switched to ${p.name}`);
        } catch (err) {
          toast.danger(errorMessage(err));
        } finally {
          setPending(false);
        }
      }}
      hint="You will switch to the new project."
      action={
        <Button type="submit" size="sm" variant="secondary" isPending={pending} isDisabled={!name.trim()}>
          Create project
        </Button>
      }
    >
      <TextField className="max-w-sm" value={name} onChange={setName} isRequired maxLength={100}>
        <Label>Name</Label>
        <Input placeholder="Payments staging" />
      </TextField>
    </Section>
  );
}
