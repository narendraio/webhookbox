"use client";

import { create } from "zustand";
import { api, ApiError } from "@/lib/api";
import type { MeResponse, Project, ProjectRole, User } from "@/lib/types";

const PROJECT_KEY = "wb.currentProject";

type Status = "idle" | "loading" | "authenticated" | "anonymous";

interface SessionState {
  status: Status;
  user: User | null;
  projects: Project[];
  currentProjectId: string | null;
  load: () => Promise<void>;
  login: (email: string, password: string) => Promise<void>;
  register: (email: string, password: string, name: string) => Promise<void>;
  logout: () => Promise<void>;
  setCurrentProject: (id: string) => void;
  upsertProject: (project: Project) => void;
  removeProject: (id: string) => void;
}

function pickProject(projects: Project[]): string | null {
  if (projects.length === 0) return null;
  const saved = typeof window !== "undefined" ? window.localStorage.getItem(PROJECT_KEY) : null;
  return projects.find((p) => p.id === saved)?.id ?? projects[0].id;
}

export const useSession = create<SessionState>((set, get) => {
  const applyMe = (me: MeResponse) =>
    set({
      status: "authenticated",
      user: me.user,
      projects: me.projects,
      currentProjectId: pickProject(me.projects),
    });

  return {
    status: "idle",
    user: null,
    projects: [],
    currentProjectId: null,

    load: async () => {
      if (get().status === "loading") return;
      set({ status: "loading" });
      try {
        applyMe(await api<MeResponse>("/auth/me"));
      } catch (err) {
        if (err instanceof ApiError && err.status === 401) {
          set({ status: "anonymous", user: null, projects: [], currentProjectId: null });
          return;
        }
        set({ status: "idle" });
        throw err;
      }
    },

    login: async (email, password) => {
      applyMe(await api<MeResponse>("/auth/login", { method: "POST", body: { email, password } }));
    },

    register: async (email, password, name) => {
      applyMe(await api<MeResponse>("/auth/register", { method: "POST", body: { email, password, name } }));
    },

    logout: async () => {
      await api<void>("/auth/logout", { method: "POST" });
      set({ status: "anonymous", user: null, projects: [], currentProjectId: null });
    },

    setCurrentProject: (id) => {
      window.localStorage.setItem(PROJECT_KEY, id);
      set({ currentProjectId: id });
    },

    upsertProject: (project) =>
      set((s) => {
        const existing = s.projects.find((p) => p.id === project.id);
        const merged = { ...project, role: project.role ?? existing?.role };
        return {
          projects: existing ? s.projects.map((p) => (p.id === project.id ? merged : p)) : [...s.projects, merged],
        };
      }),

    removeProject: (id) =>
      set((s) => {
        const projects = s.projects.filter((p) => p.id !== id);
        return {
          projects,
          currentProjectId: s.currentProjectId === id ? (projects[0]?.id ?? null) : s.currentProjectId,
        };
      }),
  };
});

export function useCurrentProject(): Project | null {
  return useSession((s) => s.projects.find((p) => p.id === s.currentProjectId) ?? null);
}

const RANK: Record<ProjectRole, number> = { viewer: 1, editor: 2, owner: 3 };

/** Whether the current user has at least `min` role in the current project. */
export function useCan(min: ProjectRole): boolean {
  return useSession((s) => {
    const role = s.projects.find((p) => p.id === s.currentProjectId)?.role ?? "viewer";
    return RANK[role] >= RANK[min];
  });
}
