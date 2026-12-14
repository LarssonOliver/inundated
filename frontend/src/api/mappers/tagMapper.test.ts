import { describe, it, expect } from "vitest";
import { tagMapper, toApiCreateTag, toApiUpdateTag } from "./tagMapper";

describe("tagMapper", () => {
  it("maps API Tag to domain Tag", () => {
    const apiTag = {
      id: "550e8400-e29b-41d4-a716-446655440000",
      name: "Test",
      color: "#ff0000",
      totalTimeMs: 12345,
      archived: false,
    };

    const domain = tagMapper.fromApi(apiTag);
    expect(domain).toEqual(apiTag);
  });

  it("maps domain Tag to API Tag", () => {
    const domainTag = {
      id: "550e8400-e29b-41d4-a716-446655440000",
      name: "Hello",
      color: "#00ff00",
      archived: false,
    };

    const api = tagMapper.toApi({ totalTimeMs: 12345, ...domainTag });

    expect(api).toEqual(domainTag);
  });

  it("maps domain Tag to CreateTag", () => {
    const create = toApiCreateTag({
      name: "New",
      color: "#123456",
      archived: false,
    });

    expect(create).toEqual({
      name: "New",
      color: "#123456",
    });
  });

  it("maps partial domain Tag to UpdateTag", () => {
    const update = toApiUpdateTag({
      color: "#abcdef",
    });

    expect(update).toEqual({
      color: "#abcdef",
    });
  });

  it("maps archived in UpdateTag when provided", () => {
    const update = toApiUpdateTag({
      archived: true,
    });

    expect(update).toEqual({
      archived: true,
    });
  });

  it("omits undefined fields in UpdateTag", () => {
    const update = toApiUpdateTag({
      name: undefined,
      color: "#000000",
    });

    expect(update).toEqual({
      color: "#000000",
    });
  });

  it("keeps the owner of a flex tag", () => {
    const domain = tagMapper.fromApi({
      id: "t1",
      name: "Acme",
      color: "#ff0000",
      archived: false,
      owner: { kind: "project_flex_deposit", id: "p1" },
    });
    expect(domain.owner).toEqual({ kind: "project_flex_deposit", id: "p1" });
  });
});
