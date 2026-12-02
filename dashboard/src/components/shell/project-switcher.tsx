"use client";

import { ListBox, Select } from "@heroui/react";
import { useSession } from "@/stores/session";

export function ProjectSwitcher() {
  const projects = useSession((s) => s.projects);
  const currentProjectId = useSession((s) => s.currentProjectId);
  const setCurrentProject = useSession((s) => s.setCurrentProject);

  return (
    <Select
      aria-label="Project"
      className="w-full"
      value={currentProjectId}
      onChange={(key) => {
        if (typeof key === "string") setCurrentProject(key);
      }}
    >
      <Select.Trigger>
        <Select.Value />
        <Select.Indicator />
      </Select.Trigger>
      <Select.Popover>
        <ListBox>
          {projects.map((p) => (
            <ListBox.Item key={p.id} id={p.id} textValue={p.name}>
              {p.name}
              <ListBox.ItemIndicator />
            </ListBox.Item>
          ))}
        </ListBox>
      </Select.Popover>
    </Select>
  );
}
