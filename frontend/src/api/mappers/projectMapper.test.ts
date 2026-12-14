import { describe, it, expect } from "vitest";
import { projectMapper, toApiCreateProject, toApiUpdateProject } from "@/api/mappers/projectMapper";
import type { Project } from "@/model";
import type * as Api from "@/api/generated/models";

describe("projectMapper", () => {
  describe("fromApi", () => {
    it("maps a full API Project to a domain Project", () => {
      const apiProject: Api.Project = {
        flexEnabled: false,
        id: "550e8400-e29b-41d4-a716-446655440000",
        tagId: "tag-550e8400-e29b-41d4-a716-446655440000",
        name: "My Project",
        color: "#ff0000",
        timeBudgetHours: 42,
        tagIds: new Set([
          "11111111-1111-1111-1111-111111111111",
          "22222222-2222-2222-2222-222222222222",
        ]),
        totalTimeMs: 123456789,
        archived: false,
      };

      const result = projectMapper.fromApi(apiProject);

      expect(result).toEqual({
        id: "550e8400-e29b-41d4-a716-446655440000",
        tagId: "tag-550e8400-e29b-41d4-a716-446655440000",
        name: "My Project",
        color: "#ff0000",
        timeBudgetHours: 42,
        tagIds: new Set([
          "11111111-1111-1111-1111-111111111111",
          "22222222-2222-2222-2222-222222222222",
        ]),
        totalTimeMs: 123456789,
        archived: false,
        flexEnabled: false,
      });
    });

    it("maps the flex fields", () => {
      const result = projectMapper.fromApi({
        flexEnabled: true,
        flexDepositTagId: "deposit",
        flexWithdrawalTagId: "withdrawal",
        flexBalanceMs: -7200000,
        id: "p1",
        tagId: "pt1",
        name: "Flex",
        color: "#000000",
        archived: false,
      });

      expect(result).toMatchObject({
        flexEnabled: true,
        flexDepositTagId: "deposit",
        flexWithdrawalTagId: "withdrawal",
        flexBalanceMs: -7200000,
      });
    });

    it("maps missing tagIds to an empty Set", () => {
      const apiProject: Api.Project = {
        flexEnabled: false,
        id: "550e8400-e29b-41d4-a716-446655440001",
        tagId: "tag-550e8400-e29b-41d4-a716-446655440001",
        name: "No Tags",
        color: "#000000",
        timeBudgetHours: 10,
        tagIds: undefined,
        archived: false,
      };

      const result = projectMapper.fromApi(apiProject);

      expect(result.tagIds).toBeInstanceOf(Set);
      expect(result.tagIds.size).toBe(0);
    });
  });
});

describe("toApiCreateProject", () => {
  it("maps a domain CreateProject to API CreateProject", () => {
    const domain: Omit<Project, "id"> = {
      name: "New Project",
      color: "#abcdef",
      timeBudgetHours: 12,
      tagIds: new Set([
        "cccccccc-cccc-cccc-cccc-cccccccccccc",
        "dddddddd-dddd-dddd-dddd-dddddddddddd",
      ]),
      flexEnabled: false,
      archived: false,
    };

    const result = toApiCreateProject(domain);

    expect(result).toEqual({
      name: "New Project",
      color: "#abcdef",
      timeBudgetHours: 12,
      tagIds: new Set([
        "cccccccc-cccc-cccc-cccc-cccccccccccc",
        "dddddddd-dddd-dddd-dddd-dddddddddddd",
      ]),
      flexEnabled: false,
    });
  });
});

describe("toApiUpdateProject", () => {
  it("maps only provided fields", () => {
    const patch: Partial<Omit<Project, "id">> = {
      name: "Updated Name",
      timeBudgetHours: 50,
    };

    const result = toApiUpdateProject(patch);

    expect(result).toEqual({
      name: "Updated Name",
      timeBudgetHours: 50,
    });
  });

  it("includes tagIds when provided and non-empty", () => {
    const patch: Partial<Omit<Project, "id">> = {
      tagIds: new Set(["eeeeeeee-eeee-eeee-eeee-eeeeeeeeeeee"]),
    };

    const result = toApiUpdateProject(patch);

    expect(result).toEqual({
      tagIds: new Set(["eeeeeeee-eeee-eeee-eeee-eeeeeeeeeeee"]),
    });
  });

  it("maps archived when provided", () => {
    const patch: Partial<Omit<Project, "id">> = {
      archived: true,
    };

    const result = toApiUpdateProject(patch);

    expect(result).toEqual({
      archived: true,
    });
  });

  it("returns an empty object when patch is empty", () => {
    const result = toApiUpdateProject({});

    expect(result).toEqual({});
  });

  describe("writes", () => {
    const project: Omit<Project, "id"> = {
      name: "P",
      color: "#000000",
      tagIds: new Set(),
      archived: false,
      flexEnabled: true,
    };

    it("sends flexEnabled on create", () => {
      expect(toApiCreateProject(project).flexEnabled).toBe(true);
    });

    it("sends flexEnabled on update, even when turned off", () => {
      expect(toApiUpdateProject({ flexEnabled: false })).toEqual({ flexEnabled: false });
      expect(toApiUpdateProject({})).toEqual({});
    });
  });
});
