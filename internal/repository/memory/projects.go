package memory

import (
	"bytes"
	"cmp"
	"context"
	"slices"
	"time"

	"github.com/google/uuid"
	"github.com/larssonoliver/inundated/internal/model"
	"github.com/larssonoliver/inundated/internal/utils"
)

// CreateProject implements [repository.ProjectRepository].
func (t *MemoryStore) CreateProject(ctx context.Context, scope model.OwnerScope, project model.Project) (model.Project, error) {
	if project.Name == "" || project.Color == "" || !utils.IsValidColor(project.Color) {
		return model.Project{}, model.ErrInvalidArgument
	}

	t.mu.Lock()
	defer t.mu.Unlock()

	var tagIds []uuid.UUID

	if project.TagIds != nil {
		if !t.tagsUsable(scope, model.TagHolderProject, project.TagIds, nil) {
			return model.Project{}, model.ErrInvalidReference
		}

		deduped := utils.DedupeUUIDs(project.TagIds)
		tagIds = make([]uuid.UUID, len(deduped))
		copy(tagIds, deduped)
	} else {
		tagIds = []uuid.UUID{}
	}

	newId := uuid.New()
	// The project tag's name and color follow the project's.
	tag := model.Tag{
		Id:     uuid.New(),
		Name:   project.Name,
		Color:  project.Color,
		UserId: scope.UserID(),
		Owner:  &model.TagOwner{Kind: model.TagOwnerProject, Id: newId},
	}
	newProject := model.Project{
		Id:         newId,
		Name:       project.Name,
		Color:      project.Color,
		TimeBudget: project.TimeBudget,
		TagId:      tag.Id,
		TagIds:     tagIds,
		UserId:     scope.UserID(),
	}

	t.tags = append(t.tags, tag)
	if project.FlexEnabled {
		newProject.FlexEnabled = true
		newProject.Flex = t.addFlexTags(scope, newProject)
	}
	t.projects = append(t.projects, newProject)
	return detached(newProject), nil
}

// GetProject implements [repository.ProjectRepository].
func (t *MemoryStore) GetProject(ctx context.Context, scope model.OwnerScope, id uuid.UUID) (model.Project, error) {
	t.mu.RLock()
	defer t.mu.RUnlock()

	idx := slices.IndexFunc(t.projects, func(p model.Project) bool { return p.Id == id })
	if idx == -1 || !matchesScope(t.projects[idx].UserId, scope) {
		return model.Project{}, model.ErrNotFound
	}

	return detached(t.projects[idx]), nil
}

// ListProjects implements [repository.ProjectRepository].
func (t *MemoryStore) ListProjects(ctx context.Context, scope model.OwnerScope, params model.PaginationParams) (model.Page[model.Project], error) {
	t.mu.RLock()
	defer t.mu.RUnlock()

	all := make([]model.Project, 0, len(t.projects))
	for _, p := range t.projects {
		if matchesScope(p.UserId, scope) && (params.IncludeArchived || !p.Archived) {
			all = append(all, detached(p))
		}
	}

	// As the Postgres store orders them: active projects by name, then
	// archived ones most recently archived first.
	slices.SortFunc(all, func(a, b model.Project) int {
		return cmp.Or(
			model.CompareArchived(a.ArchivedAt, b.ArchivedAt),
			model.CompareNames(a.Name, b.Name),
			bytes.Compare(a.Id[:], b.Id[:]),
		)
	})

	total := len(all)
	start := min(params.Offset, total)
	end := min(start+params.Limit, total)

	return model.Page[model.Project]{
		Data:       all[start:end],
		TotalCount: total,
		Limit:      params.Limit,
		Offset:     params.Offset,
	}, nil
}

// UpdateProject implements [repository.ProjectRepository].
func (t *MemoryStore) UpdateProject(ctx context.Context, scope model.OwnerScope, project model.Project) (model.Project, error) {
	if project.Name == "" || project.Color == "" || !utils.IsValidColor(project.Color) {
		return model.Project{}, model.ErrInvalidArgument
	}

	t.mu.Lock()
	defer t.mu.Unlock()

	idx := slices.IndexFunc(t.projects, func(p model.Project) bool {
		return p.Id == project.Id && matchesScope(p.UserId, scope)
	})
	if idx == -1 {
		return model.Project{}, model.ErrNotFound
	}
	if project.TagIds != nil {
		if !t.tagsUsable(scope, model.TagHolderProject, project.TagIds, t.projects[idx].TagIds) {
			return model.Project{}, model.ErrInvalidReference
		}
		project.TagIds = utils.DedupeUUIDs(project.TagIds)
	}

	now := time.Now().UTC()
	project.UserId = t.projects[idx].UserId
	project.TagId = t.projects[idx].TagId
	project.Flex = t.projects[idx].Flex
	project.SetArchivedAt(model.ArchivedAtAfter(t.projects[idx].ArchivedAt, project.Archived, now))
	// Disabling flex keeps its tags, archived, so the timespans carrying
	// them keep them for when it's enabled again.
	switch {
	case project.FlexEnabled && project.Flex == nil:
		project.Flex = t.addFlexTags(scope, project)
	case project.FlexEnabled:
		delete(t.flexDisabledAt, project.Id)
	case project.Flex != nil:
		if _, ok := t.flexDisabledAt[project.Id]; !ok {
			t.flexDisabledAt[project.Id] = now
		}
	}
	t.projects[idx] = project

	owned := ownedTagIds(project)
	for i := range t.tags {
		if _, ok := owned[t.tags[i].Id]; ok {
			t.tags[i].Name = project.Name
			t.tags[i].Color = project.Color
		}
	}
	return detached(project), nil
}

// DeleteProject implements [repository.ProjectRepository].
func (t *MemoryStore) DeleteProject(ctx context.Context, scope model.OwnerScope, id uuid.UUID) error {
	t.mu.Lock()
	defer t.mu.Unlock()

	idx := slices.IndexFunc(t.projects, func(p model.Project) bool {
		return p.Id == id && matchesScope(p.UserId, scope)
	})
	if idx == -1 {
		return model.ErrNotFound
	}

	// A project with time attributed to its owned tags can only be
	// archived. Time reaching it only through its linked tags stays with
	// those tags.
	owned := ownedTagIds(t.projects[idx])
	for _, span := range t.timespans {
		if matchesScope(span.UserId, scope) && t.timespanHasAnyTag(span, owned) {
			return model.ErrConflict
		}
	}

	// The owned tags go with their project.
	t.projects = slices.Delete(t.projects, idx, idx+1)
	delete(t.flexDisabledAt, id)
	t.deleteTags(func(tagId uuid.UUID) bool {
		_, ok := owned[tagId]
		return ok
	})
	return nil
}

// addFlexTags adds project's flex deposit and withdrawal tags, whose name
// and color follow the project's. Callers must hold t.mu for writing.
func (t *MemoryStore) addFlexTags(scope model.OwnerScope, project model.Project) *model.ProjectFlex {
	newTag := func(kind model.TagOwnerKind) uuid.UUID {
		tag := model.Tag{
			Id:     uuid.New(),
			Name:   project.Name,
			Color:  project.Color,
			UserId: scope.UserID(),
			Owner:  &model.TagOwner{Kind: kind, Id: project.Id},
		}
		t.tags = append(t.tags, tag)
		return tag.Id
	}
	return &model.ProjectFlex{
		DepositTagId:    newTag(model.TagOwnerProjectFlexDeposit),
		WithdrawalTagId: newTag(model.TagOwnerProjectFlexWithdrawal),
	}
}

// ownedTagIds returns the tags project owns: its project tag and any flex
// tags.
func ownedTagIds(project model.Project) map[uuid.UUID]struct{} {
	owned := map[uuid.UUID]struct{}{project.TagId: {}}
	if project.Flex != nil {
		owned[project.Flex.DepositTagId] = struct{}{}
		owned[project.Flex.WithdrawalTagId] = struct{}{}
	}
	return owned
}

// detached returns project with its own copy of Flex, so a caller filling
// in Balance doesn't write through to the stored project.
func detached(project model.Project) model.Project {
	if project.Flex != nil {
		flex := *project.Flex
		project.Flex = &flex
	}
	return project
}
