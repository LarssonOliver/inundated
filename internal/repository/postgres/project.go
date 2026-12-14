package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/larssonoliver/inundated/internal/model"
	"github.com/larssonoliver/inundated/internal/utils"
)

func (r *PostgresStore) GetProject(ctx context.Context, scope model.OwnerScope, id uuid.UUID) (model.Project, error) {
	if id == uuid.Nil {
		return model.Project{}, fmt.Errorf("GetProject: %w", errNilId)
	}

	ownerSQL, args := ownerPredicate("user_id", scope, []any{id})
	q := `
		SELECT ` + projectColumnsSQL + `
		FROM projects
		WHERE id = $1 AND deleted_at IS NULL AND ` + ownerSQL

	p, err := scanProject(r.db.QueryRow(ctx, q, args...))
	if errors.Is(err, pgx.ErrNoRows) {
		return model.Project{}, fmt.Errorf("GetProject %s: %w", id, model.ErrNotFound)
	}
	if err != nil {
		return model.Project{}, fmt.Errorf("GetProject: %w", err)
	}

	p.TagIds, err = r.projectTagIds(ctx, r.db, id)
	if err != nil {
		return model.Project{}, err
	}
	return p, nil
}

func (r *PostgresStore) ListProjects(ctx context.Context, scope model.OwnerScope, params model.PaginationParams) (model.Page[model.Project], error) {
	archivedSQL := archivedFilter(params.IncludeArchived)

	countOwnerSQL, countArgs := ownerPredicate("user_id", scope, nil)
	countQ := `
		SELECT COUNT(*)
		FROM projects
		WHERE deleted_at IS NULL AND ` + archivedSQL + countOwnerSQL

	var totalCount int
	if err := r.db.QueryRow(ctx, countQ, countArgs...).Scan(&totalCount); err != nil {
		return model.Page[model.Project]{}, fmt.Errorf("ListProjects count: %w", err)
	}

	dataOwnerSQL, args := ownerPredicate("user_id", scope, []any{params.Limit, params.Offset})
	dataQ := `
		SELECT ` + projectColumnsSQL + `
		FROM projects
		WHERE deleted_at IS NULL AND ` + archivedSQL + dataOwnerSQL + `
		ORDER BY archived_at IS NOT NULL, archived_at DESC, lower(name) COLLATE "C", name COLLATE "C", id
		LIMIT $1 OFFSET $2`

	rows, err := r.db.Query(ctx, dataQ, args...)
	if err != nil {
		return model.Page[model.Project]{}, fmt.Errorf("ListProjects: %w", err)
	}
	defer rows.Close()

	var projects []model.Project

	for rows.Next() {
		p, err := scanProject(rows)
		if err != nil {
			return model.Page[model.Project]{}, fmt.Errorf("ListProjects scan: %w", err)
		}
		projects = append(projects, p)
	}

	if err := rows.Err(); err != nil {
		return model.Page[model.Project]{}, fmt.Errorf("ListProjects rows: %w", err)
	}

	var tagErr error
	for i := range projects {
		projects[i].TagIds, tagErr = r.projectTagIds(ctx, r.db, projects[i].Id)
		if tagErr != nil {
			return model.Page[model.Project]{}, tagErr
		}
	}

	if projects == nil {
		projects = []model.Project{}
	}

	return model.Page[model.Project]{
		Data:       projects,
		TotalCount: totalCount,
		Limit:      params.Limit,
		Offset:     params.Offset,
	}, nil
}

func (r *PostgresStore) CreateProject(ctx context.Context, scope model.OwnerScope, project model.Project) (model.Project, error) {
	if project.Name == "" {
		return model.Project{}, fmt.Errorf("CreateProject: name must not be empty: %w", model.ErrInvalidArgument)
	}
	if project.Id == uuid.Nil {
		project.Id = uuid.New()
	}
	project.TagIds = utils.DedupeUUIDs(project.TagIds)

	var created model.Project
	err := r.withTx(ctx, func(q Querier) error {
		ok, err := r.tagsInScope(ctx, q, scope, project.TagIds, model.TagHolderProject, noAssociatedTags)
		if err != nil {
			return err
		}
		if !ok {
			return fmt.Errorf("CreateProject: %w", model.ErrInvalidReference)
		}

		tagId, err := insertProjectOwnedTag(ctx, q, scope, project)
		if err != nil {
			return fmt.Errorf("CreateProject tag: %w", err)
		}
		var depositTagId, withdrawalTagId *uuid.UUID
		if project.FlexEnabled {
			flex, err := insertFlexTags(ctx, q, scope, project)
			if err != nil {
				return fmt.Errorf("CreateProject flex tags: %w", err)
			}
			depositTagId, withdrawalTagId = &flex.DepositTagId, &flex.WithdrawalTagId
		}

		insert := `
			INSERT INTO projects (id, name, color, time_budget, user_id, tag_id, flex_deposit_tag_id, flex_withdrawal_tag_id)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
			RETURNING ` + projectColumnsSQL
		created, err = scanProject(q.QueryRow(ctx, insert,
			project.Id, project.Name, project.Color, project.TimeBudget, scope.UserID(), tagId, depositTagId, withdrawalTagId))
		if err != nil {
			return fmt.Errorf("CreateProject: %w", err)
		}
		return setLinkedTags(ctx, q, "project_tags", "project_id", created.Id, project.TagIds)
	})
	if err != nil {
		return model.Project{}, err
	}
	created.TagIds = project.TagIds
	return created, nil
}

func (r *PostgresStore) UpdateProject(ctx context.Context, scope model.OwnerScope, project model.Project) (model.Project, error) {
	if project.Id == uuid.Nil {
		return model.Project{}, fmt.Errorf("UpdateProject: %w", errNilId)
	}
	if project.Name == "" {
		return model.Project{}, fmt.Errorf("UpdateProject: name must not be empty: %w", model.ErrInvalidArgument)
	}
	project.TagIds = utils.DedupeUUIDs(project.TagIds)

	var updated model.Project
	err := r.withTx(ctx, func(q Querier) error {
		ok, err := r.tagsInScope(ctx, q, scope, project.TagIds, model.TagHolderProject, func() ([]uuid.UUID, error) {
			return r.projectTagIds(ctx, q, project.Id)
		})
		if err != nil {
			return err
		}
		if !ok {
			return fmt.Errorf("UpdateProject: %w", model.ErrInvalidReference)
		}

		ownerSQL, args := ownerPredicate("user_id", scope, []any{project.Id, project.Name, project.Color, project.TimeBudget, project.Archived, project.FlexEnabled})
		// Disabling flex only records when; the flex tags stay, archived,
		// so the timespans carrying them keep them for when it's enabled
		// again.
		update := `
			UPDATE projects SET name = $2, color = $3, time_budget = $4,
				archived_at = CASE WHEN $5 THEN COALESCE(archived_at, now()) ELSE NULL END,
				flex_disabled_at = CASE WHEN $6 OR flex_deposit_tag_id IS NULL THEN NULL ELSE COALESCE(flex_disabled_at, now()) END
			WHERE id = $1 AND deleted_at IS NULL AND ` + ownerSQL + `
			RETURNING ` + projectColumnsSQL
		updated, err = scanProject(q.QueryRow(ctx, update, args...))
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("UpdateProject %s: %w", project.Id, model.ErrNotFound)
		}
		if err != nil {
			return fmt.Errorf("UpdateProject: %w", err)
		}
		ownedTagIds := []uuid.UUID{updated.TagId}
		if updated.Flex != nil {
			ownedTagIds = append(ownedTagIds, updated.Flex.DepositTagId, updated.Flex.WithdrawalTagId)
		}
		// Skipping an unchanged tag avoids locking it against the task
		// tree changes that share-lock it (see refresh_task_effective_tags).
		// Updating the owned tags in one unordered statement is deadlock-safe:
		// FOR NO KEY UPDATE doesn't conflict with tagsInScope's FOR KEY SHARE,
		// tasks can't carry flex tags so the task-tree trigger only share-locks
		// the project tag, DeleteTag never locks owned tags, and DeleteProject,
		// the only FOR UPDATE locker of owned tags, takes the project row first.
		syncTags := `UPDATE tags SET name = $2, color = $3 WHERE id = ANY($1) AND (name, color) IS DISTINCT FROM ($2, $3)`
		if _, err := q.Exec(ctx, syncTags, ownedTagIds, updated.Name, updated.Color); err != nil {
			return fmt.Errorf("UpdateProject tag: %w", err)
		}
		if project.FlexEnabled && updated.Flex == nil {
			// The update above holds the project row, so no other enable
			// can get here for it first.
			flex, err := insertFlexTags(ctx, q, scope, updated)
			if err != nil {
				return fmt.Errorf("UpdateProject flex tags: %w", err)
			}
			if _, err := q.Exec(ctx,
				`UPDATE projects SET flex_deposit_tag_id = $2, flex_withdrawal_tag_id = $3 WHERE id = $1`,
				updated.Id, flex.DepositTagId, flex.WithdrawalTagId,
			); err != nil {
				return fmt.Errorf("UpdateProject flex tags: %w", err)
			}
			updated.Flex = &flex
			updated.FlexEnabled = true
		}
		return setLinkedTags(ctx, q, "project_tags", "project_id", updated.Id, project.TagIds)
	})
	if err != nil {
		return model.Project{}, err
	}
	updated.TagIds = project.TagIds
	return updated, nil
}

func (r *PostgresStore) DeleteProject(ctx context.Context, scope model.OwnerScope, id uuid.UUID) error {
	if id == uuid.Nil {
		return fmt.Errorf("DeleteProject: %w", errNilId)
	}

	ownerSQL, args := ownerPredicate("user_id", scope, []any{id})
	lockProject := `
		SELECT tag_id, flex_deposit_tag_id, flex_withdrawal_tag_id FROM projects
		WHERE id = $1 AND deleted_at IS NULL AND ` + ownerSQL + `
		FOR UPDATE`

	return r.withTx(ctx, func(tx Querier) error {
		var tagId uuid.UUID
		var depositTagId, withdrawalTagId *uuid.UUID
		err := tx.QueryRow(ctx, lockProject, args...).Scan(&tagId, &depositTagId, &withdrawalTagId)
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("DeleteProject %s: %w", id, model.ErrNotFound)
		}
		if err != nil {
			return fmt.Errorf("DeleteProject: %w", err)
		}

		ownedTagIds := []uuid.UUID{tagId}
		if depositTagId != nil && withdrawalTagId != nil {
			ownedTagIds = append(ownedTagIds, *depositTagId, *withdrawalTagId)
		}

		// Lock the project's owned tags before checking for attributed
		// time. A timespan or task attaching one locks it (see tagsInScope),
		// as does a task tree change that makes it a task's effective tag
		// (see refresh_task_effective_tags), so each of those either
		// commits first and shows up below, or waits and then finds the
		// tag deleted. A timespan attaching the task tag of a task that
		// carries it needs no lock: it writes nothing that names the
		// project tag, and deleting the tag drops it from every task's
		// effective tags, so a timespan committing after this check counts
		// toward nothing, just as if it had been logged after the delete.
		// Locking only these tags, after the project row, keeps the order
		// UpdateProject takes them in, and locking them in id order keeps
		// the order tagsInScope takes them in.
		if _, err := tx.Exec(ctx, `SELECT id FROM tags WHERE id = ANY($1) ORDER BY id FOR UPDATE`, ownedTagIds); err != nil {
			return fmt.Errorf("DeleteProject lock tag: %w", err)
		}

		// A project with time attributed to its owned tags can only be
		// archived: deleting them would leave that time counting toward
		// nothing. Time reaching it only through its linked tags stays with
		// those tags.
		timespanOwnerSQL, checkArgs := ownerPredicate("t.user_id", scope, []any{ownedTagIds})
		var attributed bool
		if err := tx.QueryRow(ctx, `
			SELECT EXISTS (
				SELECT 1 FROM timespans t
				WHERE t.deleted_at IS NULL
					AND `+timespanOwnerSQL+`
					AND `+timespanHasEffectiveTagSQL("t.id", "$1")+`
			)`, checkArgs...).Scan(&attributed); err != nil {
			return fmt.Errorf("DeleteProject: %w", err)
		}
		if attributed {
			return fmt.Errorf("DeleteProject %s: has attributed time: %w", id, model.ErrConflict)
		}

		if _, err := tx.Exec(ctx, `UPDATE projects SET deleted_at = now() WHERE id = $1`, id); err != nil {
			return fmt.Errorf("DeleteProject: %w", err)
		}
		// The owned tags go with their project.
		if _, err := tx.Exec(ctx, `UPDATE tags SET deleted_at = now() WHERE id = ANY($1) AND deleted_at IS NULL`, ownedTagIds); err != nil {
			return fmt.Errorf("DeleteProject tag: %w", err)
		}
		return nil
	})
}

const projectColumnsSQL = `id, name, color, time_budget, user_id, archived_at, tag_id,
	flex_deposit_tag_id, flex_withdrawal_tag_id, flex_disabled_at`

// scanProject scans a row of projectColumnsSQL.
func scanProject(row pgx.Row) (model.Project, error) {
	var p model.Project
	var archivedAt, flexDisabledAt *time.Time
	var depositTagId, withdrawalTagId *uuid.UUID
	if err := row.Scan(&p.Id, &p.Name, &p.Color, &p.TimeBudget, &p.UserId, &archivedAt, &p.TagId,
		&depositTagId, &withdrawalTagId, &flexDisabledAt); err != nil {
		return model.Project{}, err
	}
	p.SetArchivedAt(archivedAt)
	if depositTagId != nil && withdrawalTagId != nil {
		p.Flex = &model.ProjectFlex{DepositTagId: *depositTagId, WithdrawalTagId: *withdrawalTagId}
		p.FlexEnabled = flexDisabledAt == nil
	}
	return p, nil
}

// insertProjectOwnedTag inserts a tag owned by project, whose name and
// color follow the project's, and returns its id.
func insertProjectOwnedTag(ctx context.Context, q Querier, scope model.OwnerScope, project model.Project) (uuid.UUID, error) {
	id := uuid.New()
	_, err := q.Exec(ctx,
		`INSERT INTO tags (id, name, color, user_id) VALUES ($1, $2, $3, $4)`,
		id, project.Name, project.Color, scope.UserID(),
	)
	return id, err
}

// insertFlexTags inserts project's flex deposit and withdrawal tags.
func insertFlexTags(ctx context.Context, q Querier, scope model.OwnerScope, project model.Project) (model.ProjectFlex, error) {
	depositTagId, err := insertProjectOwnedTag(ctx, q, scope, project)
	if err != nil {
		return model.ProjectFlex{}, err
	}
	withdrawalTagId, err := insertProjectOwnedTag(ctx, q, scope, project)
	if err != nil {
		return model.ProjectFlex{}, err
	}
	return model.ProjectFlex{DepositTagId: depositTagId, WithdrawalTagId: withdrawalTagId}, nil
}

// projectTagIds returns the live tag IDs linked to a project (see
// linkedTagIds).
func (r *PostgresStore) projectTagIds(ctx context.Context, q Querier, projectId uuid.UUID) ([]uuid.UUID, error) {
	ids, err := linkedTagIds(ctx, q, "project_tags", "project_id", []uuid.UUID{projectId})
	return ids[projectId], err
}

// tagsInScope reports whether every id refers to a live tag owned by scope
// that holder may carry (see model.TagHolder.MayCarry).
// An archived tag is only acceptable if it's already in the set alreadyAssociated
// returns (i.e. it was attached to this project/timespan before this call) -
// that keeps existing associations with a since-archived tag intact across
// unrelated edits, while still blocking a fresh attachment of an archived
// tag that a picker would never surface. alreadyAssociated is called at most
// once, and only if an archived tag is actually encountered, since the vast
// majority of calls reference no archived tags at all.
func (r *PostgresStore) tagsInScope(ctx context.Context, q Querier, scope model.OwnerScope, tagIds []uuid.UUID, holder model.TagHolder, alreadyAssociated func() ([]uuid.UUID, error)) (bool, error) {
	if len(tagIds) == 0 {
		return true, nil
	}

	carried := []string{}
	for _, kind := range holder.CarriedOwnerKinds() {
		carried = append(carried, string(kind))
	}
	ownerSQL, args := ownerPredicate("t.user_id", scope, []any{tagIds, carried})
	query := `
		SELECT t.id, ` + tagArchivedAtSQL + ` FROM ` + tagFromSQL + `
		WHERE t.id = ANY($1) AND t.deleted_at IS NULL
			AND (o.tag_id IS NULL OR o.kind = ANY($2))
			AND ` + ownerSQL
	// Key-share-lock the tags until the caller's transaction ends, so a
	// concurrent delete (of the tag, or of the owner of an owned tag)
	// either waits for this write or has already happened and fails the
	// deleted_at check above. Every delete locks its tags FOR UPDATE first,
	// the only mode this conflicts with. A plain share lock would also
	// block renames: UpdateTask and UpdateProject each rewrite their own
	// owned tag after checking the others, so a project linking a task's
	// tag and that task carrying the project's tag would deadlock.
	// Locking in id order avoids deadlocking with DeleteTask, which locks
	// its task tags the same way.
	query += ` ORDER BY t.id FOR KEY SHARE OF t`
	rows, err := q.Query(ctx, query, args...)
	if err != nil {
		return false, fmt.Errorf("tagsInScope: %w", err)
	}

	// Fully drain and close rows before calling alreadyAssociated() below -
	// issuing another query against q (the same connection, when q is a
	// transaction) while this result set is still open would fail.
	var archivedIds []uuid.UUID
	found := 0
	for rows.Next() {
		var id uuid.UUID
		var archivedAt *time.Time
		if err := rows.Scan(&id, &archivedAt); err != nil {
			rows.Close()
			return false, fmt.Errorf("tagsInScope scan: %w", err)
		}
		found++
		if archivedAt != nil {
			archivedIds = append(archivedIds, id)
		}
	}
	rowsErr := rows.Err()
	rows.Close()
	if rowsErr != nil {
		return false, fmt.Errorf("tagsInScope rows: %w", rowsErr)
	}

	if found != len(tagIds) {
		return false, nil
	}
	if len(archivedIds) == 0 {
		return true, nil
	}

	associated, err := alreadyAssociated()
	if err != nil {
		return false, err
	}
	allowedArchived := make(map[uuid.UUID]bool, len(associated))
	for _, aid := range associated {
		allowedArchived[aid] = true
	}
	for _, id := range archivedIds {
		if !allowedArchived[id] {
			return false, nil
		}
	}

	return true, nil
}
