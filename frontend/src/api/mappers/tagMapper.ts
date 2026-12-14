import type { Mapper } from "./index";
import type * as Api from "@/api/generated/models";
import type { Tag, TagOwnerKind } from "@/model";

// Flex owner kinds aren't modeled in the frontend yet, so their tags show as
// regular ones.
function isModeledOwnerKind(kind: Api.TagOwnerKind): kind is TagOwnerKind {
  return kind === "task" || kind === "project";
}

/**
 * Full Tag <-> API Tag mapper
 */
export const tagMapper: Mapper<Tag, Api.Tag> = {
  fromApi(apiModel: Api.Tag): Tag {
    return {
      id: apiModel.id,
      name: apiModel.name,
      color: apiModel.color,
      totalTimeMs: apiModel.totalTimeMs,
      archived: apiModel.archived,
      ...(apiModel.archivedAt !== undefined && { archivedAt: apiModel.archivedAt }),
      ...(apiModel.owner !== undefined &&
        isModeledOwnerKind(apiModel.owner.kind) && {
          owner: { kind: apiModel.owner.kind, id: apiModel.owner.id },
        }),
    };
  },
  toApi(domainModel: Tag): Api.Tag {
    return {
      id: domainModel.id,
      name: domainModel.name,
      color: domainModel.color,
      archived: domainModel.archived,
    };
  },
};

/**
 * CreateTag mapper (domain -> API)
 */
export function toApiCreateTag(domain: Omit<Tag, "id">): Api.CreateTag {
  return {
    name: domain.name,
    color: domain.color,
  };
}

/**
 * UpdateTag mapper (partial domain -> API)
 */
export function toApiUpdateTag(patch: Partial<Omit<Tag, "id">>): Api.UpdateTag {
  return {
    ...(patch.name !== undefined && { name: patch.name }),
    ...(patch.color !== undefined && { color: patch.color }),
    ...(patch.archived !== undefined && { archived: patch.archived }),
  };
}
