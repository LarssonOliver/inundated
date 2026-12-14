import { projectsApi, type ProjectsApi } from "@/api/projects";
import { useSupersededFetch } from "@/composables/useSupersededFetch";
import { useTagsStore } from "@/stores/tags";
import type { Project, ProjectStats } from "@/model";
import { acceptHMRUpdate } from "pinia";
import { defineStore } from "pinia";
import { computed, ref } from "vue";

const flexOwnerKinds = ["project_flex_deposit", "project_flex_withdrawal"] as const;

function copyProject(project: Project): Project {
  return {
    ...project,
    tagIds: new Set(project.tagIds),
  };
}

export interface PaginationState {
  limit: number;
  offset: number;
  total: number;
}

function createProjectsStore(api: ProjectsApi, now: () => number = () => Date.now()) {
  return defineStore("projects", () => {
    const projects = ref<Map<string, Project>>(new Map<string, Project>());
    // Dedupes concurrent identical-key fetches and discards a slower, stale
    // one that's since been superseded by a fetch with a different key (e.g.
    // a filter change while a fetch is in flight).
    const supersededFetch = useSupersededFetch();

    const lastFetched = ref<number | null>(null);
    const paginationState = ref<PaginationState | null>(null);
    const includeArchived = ref(false);
    const TTL = 60_000; // 1 minute

    const readOnlyProjects = computed<readonly Project[]>(() =>
      Array.from(projects.value.values()).map(copyProject),
    );

    const isLoading = supersededFetch.isLoading;

    /**
     * Fetches the first page of projects from the API and stores them locally.
     *
     * @returns A promise that resolves when the projects have been fetched.
     */
    async function fetchProjectsAlways(): Promise<void> {
      const key = `always:${includeArchived.value}`;
      await supersededFetch.run(key, async () => {
        const result = await api.listProjectsPaginated(50, 0, includeArchived.value);
        if (supersededFetch.isStale(key)) return;

        projects.value = new Map(result.data.map((project) => [project.id, project]));
        paginationState.value = result.pagination;
      });
    }

    /**
     * Sets whether archived projects should be included in future fetches,
     * clearing the cache and reloading the first page if the value changes.
     *
     * @param value - Whether archived projects should be included.
     */
    async function setIncludeArchived(value: boolean): Promise<void> {
      if (includeArchived.value === value) return;

      includeArchived.value = value;
      projects.value = new Map();
      paginationState.value = null;
      lastFetched.value = null;
      await fetchPage(50, 0);
    }

    /**
     * Fetches the first page of projects from the API if the cached projects are stale (older than TTL).
     *
     * @returns A promise that resolves when the projects have been fetched or if the cached projects are still valid.
     */
    async function fetchProjects(): Promise<void> {
      if (lastFetched.value && now() - lastFetched.value < TTL) {
        return;
      }

      await fetchProjectsAlways();
      lastFetched.value = now();
    }

    /**
     * Fetches a specific page of projects and accumulates them in the cache.
     * Used for infinite scrolling.
     *
     * @param limit - The number of items per page
     * @param offset - The offset to start from
     * @returns A promise that resolves when the page has been fetched
     */
    async function fetchPage(limit: number = 50, offset: number = 0): Promise<void> {
      const key = `${limit}:${offset}:${includeArchived.value}`;
      await supersededFetch.run(key, async () => {
        const result = await api.listProjectsPaginated(limit, offset, includeArchived.value);
        if (supersededFetch.isStale(key)) return;

        // A page-0 fetch is a fresh load (e.g. after remounting the list), so
        // start clean rather than leaving behind stale entries that no longer
        // match the current filter (e.g. a project archived elsewhere). Later
        // pages accumulate onto that, as used for infinite scrolling.
        if (offset === 0) {
          projects.value = new Map();
        }
        for (const project of result.data) {
          projects.value.set(project.id, project);
        }
        paginationState.value = result.pagination;
      });
    }

    /**
     * Gets pagination information for the currently loaded page.
     *
     * @returns Pagination state or null if no page has been fetched
     */
    function getPaginationState(): PaginationState | null {
      return paginationState.value;
    }

    /**
     * Checks if there are more items to fetch.
     *
     * @returns true if there are more items available to fetch
     */
    function hasMoreItems(): boolean {
      if (!paginationState.value) return false;
      const { limit, offset, total } = paginationState.value;
      return offset + limit < total;
    }

    /**
     * Creates a new project. Tasks it carries the tags of take its color,
     * so cached task tags are refreshed.
     *
     * @param project - The project to create.
     *
     * @returns A promise that resolves to the newly created project with
     *   correctly assigned ID.
     */
    async function createProject(project: Omit<Project, "id">): Promise<Project> {
      const newProject = await api.createProject(project);
      projects.value.set(newProject.id, newProject);
      void useTagsStore().ownerWritten({ owner: { kind: "project", id: newProject.id } });
      return copyProject(newProject);
    }

    /**
     * Fetches a project by its ID.
     *
     * @param id - The ID of the project to fetch.
     *
     * @returns A promise that resolves to the project if found, or undefined
     *  if not found.
     */
    function getProjectById(id: string): Project | undefined {
      const project = projects.value.get(id);
      if (!project) return undefined;
      return copyProject(project);
    }

    /**
     * Fetches a project by its ID with detailed information (e.g., total time spent).
     *
     * @param id - The ID of the project to fetch.
     *
     * @returns A promise that resolves to the project with detailed information if found, or undefined
     */
    async function fetchDetailedProjectById(id: string): Promise<Project> {
      const project = await api.getProject(id, true);
      return copyProject(project);
    }

    /**
     * Fetches a project by its ID, bypassing the local cache, without the
     * additional detail (e.g. totalTimeMs) fetchDetailedProjectById requests
     * - use this to resolve a project outside the cached page (e.g. one of a
     * task's assigned projects) when only its name/id is needed, to avoid
     * the server aggregating stats that won't be shown.
     *
     * @param id - The ID of the project to fetch.
     *
     * @returns A promise that resolves to the project if found, or rejects if not found.
     */
    async function fetchProjectById(id: string): Promise<Project> {
      const project = await api.getProject(id, false);
      return copyProject(project);
    }

    /**
     * Updates an existing project. Its project tag follows its name, color
     * and archived state, and its tasks' tags take its color, so the cached
     * copies of them are refreshed.
     *
     * @param project - The project to update, identified by project.id.
     *
     * @returns A promise that resolves to the updated project, or undefined
     *  if not found.
     */
    async function updateProject(project: Project): Promise<Project> {
      const { id, ...fields } = project;
      const updated = await api.updateProject(id, fields);
      projects.value.set(updated.id, updated);
      void useTagsStore().ownerWritten({ owner: { kind: "project", id }, tagId: updated.tagId });
      flexTagsWritten(id, updated);
      return copyProject(updated);
    }

    /**
     * Deletes a project by its ID, along with its project and flex tags. The
     * server refuses (409) when time is logged under any of them; archive it
     * instead. The cached copies of those tags are dropped, and its tasks'
     * tags are refreshed.
     *
     * @param id - The ID of the project to delete.
     *
     * @returns A promise that resolves when the project is deleted.
     */
    async function deleteProject(id: string): Promise<void> {
      await api.deleteProject(id);
      projects.value.delete(id);
      void useTagsStore().ownerWritten({ owner: { kind: "project", id }, deleted: true });
      for (const kind of flexOwnerKinds) {
        void useTagsStore().ownerWritten({ owner: { kind, id }, deleted: true });
      }
    }

    // A project's flex tags take their name and color from it and are
    // archived while flex is off, so a write to it can leave cached ones stale.
    function flexTagsWritten(projectId: string, project: Project): void {
      const tagIds = {
        project_flex_deposit: project.flexDepositTagId,
        project_flex_withdrawal: project.flexWithdrawalTagId,
      } as const;
      for (const kind of flexOwnerKinds) {
        void useTagsStore().ownerWritten({ owner: { kind, id: projectId }, tagId: tagIds[kind] });
      }
    }

    async function fetchProjectStats(
      projectId: string,
      metric: string,
      interval: string,
      granularity: string,
      timezone: string,
    ): Promise<ProjectStats> {
      return await api.fetchProjectStats(projectId, metric, interval, granularity, timezone);
    }

    return {
      projects: readOnlyProjects,
      isLoading,
      includeArchived,
      setIncludeArchived,
      fetchProjects,
      fetchPage,
      getPaginationState,
      hasMoreItems,
      createProject,
      getProjectById,
      fetchDetailedProjectById,
      fetchProjectById,
      updateProject,
      deleteProject,
      fetchProjectStats,
    };
  });
}

export const useProjectsStore = createProjectsStore(projectsApi);
export const __test__ = { createProjectsStore };

if (import.meta.hot) {
  import.meta.hot.accept(acceptHMRUpdate(useProjectsStore, import.meta.hot));
}
