import { beforeEach, describe, expect, it, vi, type Mocked } from "vitest";
import { __test__ } from "./projects";
import type { ProjectsApi, StatsMetric } from "./generated";

const { createProjectsApi } = __test__;

function mockGeneratedApi(): Mocked<ProjectsApi> {
  return {
    listProjects: vi.fn(),
    listProjectsPaginated: vi.fn(),
    getProject: vi.fn(),
    createProject: vi.fn(),
    updateProject: vi.fn(),
    deleteProject: vi.fn(),
    getProjectStats: vi.fn(),
    fetchProjectStats: vi.fn(),
    // eslint-disable-next-line @typescript-eslint/no-explicit-any
  } as any;
}

describe("projects API", () => {
  let api: Mocked<ProjectsApi>;

  beforeEach(() => {
    api = mockGeneratedApi();
  });

  it("listProjects maps paginated API response to domain projects", async () => {
    api.listProjects.mockResolvedValue({
      data: [
        {
          id: "1",
          tagId: "tag-1",
          flexEnabled: false,
          name: "A",
          color: "#111",
          timeBudgetHours: 2,
          tagIds: new Set(["2"]),
          archived: false,
        },
        {
          flexEnabled: false,
          id: "2",
          tagId: "tag-2",
          name: "B",
          color: "#222",
          tagIds: new Set(),
          archived: false,
        },
      ],
      pagination: { limit: 50, offset: 0, total: 2 },
    });

    const sut = createProjectsApi(api);
    const result = await sut.listProjects();

    expect(result).toEqual([
      {
        id: "1",
        tagId: "tag-1",
        flexEnabled: false,
        name: "A",
        color: "#111",
        timeBudgetHours: 2,
        tagIds: new Set(["2"]),
        archived: false,
      },
      {
        id: "2",
        tagId: "tag-2",
        flexEnabled: false,
        name: "B",
        color: "#222",
        tagIds: new Set(),
        archived: false,
      },
    ]);

    expect(api.listProjects).toHaveBeenCalledOnce();
  });

  it("listProjectsPaginated returns mapped projects with pagination info", async () => {
    api.listProjects.mockResolvedValue({
      data: [
        {
          id: "1",
          tagId: "tag-1",
          flexEnabled: false,
          name: "A",
          color: "#111",
          timeBudgetHours: 2,
          tagIds: new Set(["2"]),
          archived: false,
        },
      ],
      pagination: { limit: 50, offset: 50, total: 100 },
    });

    const sut = createProjectsApi(api);
    const result = await sut.listProjectsPaginated(50, 50);

    expect(result.data).toEqual([
      {
        id: "1",
        tagId: "tag-1",
        flexEnabled: false,
        name: "A",
        color: "#111",
        timeBudgetHours: 2,
        tagIds: new Set(["2"]),
        archived: false,
      },
    ]);
    expect(result.pagination).toEqual({ limit: 50, offset: 50, total: 100 });

    expect(api.listProjects).toHaveBeenCalledWith({
      limit: 50,
      offset: 50,
      includeArchived: false,
    });
  });

  it("listProjectsPaginated forwards includeArchived", async () => {
    api.listProjects.mockResolvedValue({
      data: [],
      pagination: { limit: 50, offset: 0, total: 0 },
    });

    const sut = createProjectsApi(api);
    await sut.listProjectsPaginated(50, 0, true);

    expect(api.listProjects).toHaveBeenCalledWith({ limit: 50, offset: 0, includeArchived: true });
  });

  it("getProject returns mapped project when found", async () => {
    api.getProject.mockResolvedValue({
      id: "abc",
      tagId: "tag-abc",
      flexEnabled: false,
      name: "Test",
      color: "#fff",
      tagIds: new Set(),
      archived: false,
    });

    const sut = createProjectsApi(api);
    const result = await sut.getProject("abc", false);

    expect(result).toEqual({
      id: "abc",
      tagId: "tag-abc",
      flexEnabled: false,
      name: "Test",
      color: "#fff",
      tagIds: new Set(),
      archived: false,
    });

    expect(api.getProject).toHaveBeenCalledWith({ projectId: "abc", include: new Set() });
  });

  it("getProject asks for the flex balance along with the time totals when detailed", async () => {
    api.getProject.mockResolvedValue({
      id: "abc",
      tagId: "tag-abc",
      flexEnabled: true,
      name: "Test",
      color: "#fff",
      tagIds: new Set(),
      archived: false,
    });

    await createProjectsApi(api).getProject("abc", true);

    expect(api.getProject).toHaveBeenCalledWith({
      projectId: "abc",
      include: new Set(["totalTimeMs", "taskTimeMs", "flexBalanceMs"]),
    });
  });

  it("createProject maps domain input and output correctly", async () => {
    api.createProject.mockResolvedValue({
      id: "new-id",
      tagId: "tag-new-id",
      flexEnabled: false,
      name: "New",
      color: "#000",
      tagIds: new Set(),
      archived: false,
    });

    const sut = createProjectsApi(api);
    const result = await sut.createProject({
      name: "New",
      color: "#000",
      tagIds: new Set(),
      flexEnabled: false,
      archived: false,
    });

    expect(api.createProject).toHaveBeenCalledWith({
      createProject: { name: "New", color: "#000", tagIds: new Set(), flexEnabled: false },
    });

    expect(result).toEqual({
      id: "new-id",
      tagId: "tag-new-id",
      flexEnabled: false,
      name: "New",
      color: "#000",
      tagIds: new Set(),
      archived: false,
    });
  });

  it("updateProject maps partial update correctly", async () => {
    api.updateProject.mockResolvedValue({
      id: "1",
      tagId: "tag-1",
      flexEnabled: false,
      name: "Updated",
      color: "#123",
      archived: false,
    });

    const sut = createProjectsApi(api);
    const result = await sut.updateProject("1", {
      name: "Updated",
    });

    expect(api.updateProject).toHaveBeenCalledWith({
      projectId: "1",
      updateProject: { name: "Updated" },
    });

    expect(result).toEqual({
      id: "1",
      tagId: "tag-1",
      flexEnabled: false,
      name: "Updated",
      color: "#123",
      tagIds: new Set(),
      archived: false,
    });
  });

  it("updateProject can toggle archived", async () => {
    api.updateProject.mockResolvedValue({
      id: "1",
      tagId: "tag-1",
      flexEnabled: false,
      name: "Updated",
      color: "#123",
      archived: true,
    });

    const sut = createProjectsApi(api);
    const result = await sut.updateProject("1", { archived: true });

    expect(api.updateProject).toHaveBeenCalledWith({
      projectId: "1",
      updateProject: { archived: true },
    });
    expect(result.archived).toBe(true);
  });

  it("deleteProject calls API with correct id", async () => {
    api.deleteProject.mockResolvedValue(undefined);

    const sut = createProjectsApi(api);
    await sut.deleteProject("dead-id");

    expect(api.deleteProject).toHaveBeenCalledWith({
      projectId: "dead-id",
    });
  });

  it("getProjectStats calls API with correct parameters", async () => {
    api.getProjectStats.mockResolvedValue({
      projectId: "proj1",
      metric: "time_spent",
      interval: "2023-01-01/2023-01-31",
      granularity: "daily",
      unit: "milliseconds",
      series: [],
    });

    const sut = createProjectsApi(api);
    await sut.fetchProjectStats("proj1", "timeSpent", "2023-01-01/2023-01-31", "daily", "UTC");

    expect(api.getProjectStats).toHaveBeenCalledWith({
      projectId: "proj1",
      metric: "timeSpent" as StatsMetric,
      interval: "2023-01-01/2023-01-31",
      granularity: "daily",
      timezone: "UTC",
    });
  });
});
