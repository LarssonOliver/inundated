import { describe, expect, it } from "vitest";
import type { Tag } from "@/model";
import {
  colorsDerivedTags,
  isDerivedTag,
  isOwnedBy,
  parseOwnerQuery,
  tagOwnerRoute,
  tagOwnerSpecs,
  tagOwnerSpec,
} from "./tagOwners";

const label: Tag = { id: "l1", name: "Design", color: "#bf616a", archived: false };
const taskTag: Tag = {
  id: "t1",
  name: "Write report",
  color: "#5e81ac",
  archived: false,
  owner: { kind: "task", id: "task-1" },
};

describe("tagOwners", () => {
  it("finds the spec of an owned tag and none for a regular tag", () => {
    expect(tagOwnerSpec(taskTag)?.prefix).toBe("#");
    expect(tagOwnerSpec(label)).toBeUndefined();
    expect(tagOwnerSpec(undefined)).toBeUndefined();
  });

  it("tells which tags take their color from other tags", () => {
    expect(isDerivedTag(taskTag)).toBe(true);
    expect(isDerivedTag({ ...label, owner: { kind: "project", id: "project-1" } })).toBe(false);
    expect(isDerivedTag(label)).toBe(false);
  });

  it("tells which tags derived tags take their color from", () => {
    expect(colorsDerivedTags(label)).toBe(true);
    expect(colorsDerivedTags({ ...label, owner: { kind: "project", id: "project-1" } })).toBe(true);
    expect(colorsDerivedTags(taskTag)).toBe(false);
  });

  it("tells owned tags apart by kind", () => {
    expect(isOwnedBy(taskTag, "task")).toBe(true);
    expect(isOwnedBy(label, "task")).toBe(false);
  });

  it("routes an owned tag to its owner", () => {
    expect(tagOwnerRoute(taskTag)).toEqual({ name: "Task", params: { id: "task-1" } });
    expect(tagOwnerRoute(label)).toBeUndefined();
    expect(tagOwnerRoute({ ...label, owner: { kind: "project", id: "project-1" } })).toEqual({
      name: "Project",
      params: { id: "project-1" },
    });
  });

  it("parses a prefixed picker query into kind and name", () => {
    expect(parseOwnerQuery("  #  write report ")).toMatchObject({
      spec: { kind: "task" },
      name: "write report",
    });
    expect(parseOwnerQuery("#")).toMatchObject({ spec: { kind: "task" }, name: "" });
    expect(parseOwnerQuery("@ website")).toMatchObject({
      spec: { kind: "project", prefix: "@" },
      name: "website",
    });
    expect(parseOwnerQuery("design")).toBeNull();
    // Only the given kinds' prefixes count.
    expect(parseOwnerQuery("@website", ["task"])).toBeNull();
  });

  it("parses the flex prefixes into their kinds", () => {
    expect(parseOwnerQuery("+Acme")).toMatchObject({
      spec: { kind: "project_flex_deposit" },
      name: "Acme",
    });
    expect(parseOwnerQuery("-Acme")).toMatchObject({
      spec: { kind: "project_flex_withdrawal" },
      name: "Acme",
    });
    expect(parseOwnerQuery("−Acme")).toMatchObject({
      spec: { kind: "project_flex_withdrawal" },
      name: "Acme",
    });
  });

  it("shows a withdrawal tag with a minus sign rather than a hyphen", () => {
    expect(tagOwnerSpecs.project_flex_withdrawal.prefix).toBe("−");
  });

  it("sends a flex tag to its project, and lets none of them be created from a picker", () => {
    const deposit: Tag = { ...label, owner: { kind: "project_flex_deposit", id: "project-1" } };
    expect(tagOwnerRoute(deposit)).toEqual({ name: "Project", params: { id: "project-1" } });
    expect(tagOwnerSpecs.project_flex_deposit.create).toBeUndefined();
    expect(tagOwnerSpecs.project_flex_withdrawal.create).toBeUndefined();
  });
});
