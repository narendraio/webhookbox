"use client";

import { Button, Card, Form, Input, Label, NumberField, TextField, toast } from "@heroui/react";
import { useEffect, useState } from "react";
import { ApiKeysCard } from "@/components/settings/api-keys-card";
import { PageHeader } from "@/components/ui";
import { api, errorMessage } from "@/lib/api";
import type { Project, ProjectSettings } from "@/lib/types";
import { useCurrentProject, useSession } from "@/stores/session";

export default function SettingsPage() {
  const project = useCurrentProject();
  if (!project) return null;

  return (
    <>
      <PageHeader title="Settings" description="Manage the current project, data retention and API access." />
      <div className="flex flex-col gap-6">
        <ProjectCard key={`p-${project.id}`} project={project} />
        <RetentionCard key={`r-${project.id}`} projectId={project.id} />
        <ApiKeysCard key={`k-${project.id}`} projectId={project.id} />
        <NewProjectCard />
      </div>
    </>
  );
}

function ProjectCard({ project }: { project: Project }) {
  const upsertProject = useSession((s) => s.upsertProject);
  const [name, setName] = useState(project.name);
  const [pending, setPending] = useState(false);

  return (
    <Card>
      <Card.Header>
        <Card.Title>Project</Card.Title>
        <Card.Description>Projects group endpoints, events, replays and API keys.</Card.Description>
      </Card.Header>
      <Card.Content>
        <Form
          className="flex flex-col gap-3 sm:flex-row sm:items-end"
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
        >
          <TextField className="sm:w-80" value={name} onChange={setName} isRequired maxLength={100}>
            <Label>Name</Label>
            <Input />
          </TextField>
          <Button type="submit" variant="secondary" isPending={pending} isDisabled={name.trim() === project.name}>
            Save
          </Button>
        </Form>
        <p className="mt-3 text-xs text-muted">
          Project ID: <code className="text-foreground">{project.id}</code>
        </p>
      </Card.Content>
    </Card>
  );
}

function RetentionCard({ projectId }: { projectId: string }) {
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
    <Card>
      <Card.Header>
        <Card.Title>Data retention</Card.Title>
        <Card.Description>Captured events older than this are deleted automatically.</Card.Description>
      </Card.Header>
      <Card.Content>
        <Form
          className="flex flex-col gap-3 sm:flex-row sm:items-end"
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
        >
          <NumberField
            className="sm:w-48"
            minValue={1}
            maxValue={365}
            value={days}
            onChange={setDays}
            isDisabled={!settings}
          >
            <Label>Retention (days)</Label>
            <NumberField.Group>
              <NumberField.DecrementButton />
              <NumberField.Input />
              <NumberField.IncrementButton />
            </NumberField.Group>
          </NumberField>
          <Button
            type="submit"
            variant="secondary"
            isPending={pending}
            isDisabled={!settings || days === settings.retention_days || Number.isNaN(days)}
          >
            Save
          </Button>
        </Form>
      </Card.Content>
    </Card>
  );
}

function NewProjectCard() {
  const upsertProject = useSession((s) => s.upsertProject);
  const setCurrentProject = useSession((s) => s.setCurrentProject);
  const [name, setName] = useState("");
  const [pending, setPending] = useState(false);

  return (
    <Card>
      <Card.Header>
        <Card.Title>New project</Card.Title>
        <Card.Description>Keep integrations separate, for example one project per app or environment.</Card.Description>
      </Card.Header>
      <Card.Content>
        <Form
          className="flex flex-col gap-3 sm:flex-row sm:items-end"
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
        >
          <TextField className="sm:w-80" value={name} onChange={setName} isRequired maxLength={100}>
            <Label>Project name</Label>
            <Input placeholder="Payments staging" />
          </TextField>
          <Button type="submit" variant="secondary" isPending={pending} isDisabled={!name.trim()}>
            Create project
          </Button>
        </Form>
      </Card.Content>
    </Card>
  );
}
