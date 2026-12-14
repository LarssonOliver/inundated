package contract_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/larssonoliver/inundated/internal/model"
	"github.com/larssonoliver/inundated/internal/repository"
	"github.com/larssonoliver/inundated/internal/repository/memory"
	"github.com/larssonoliver/inundated/internal/repository/postgres"
	"github.com/larssonoliver/inundated/test/testutils"
	"github.com/stretchr/testify/require"
)

// TestProjectFlexContract covers a project's flex account: the deposit and
// withdrawal tags it owns while flex is enabled, and keeps, archived, while
// it is disabled.
func TestProjectFlexContract(t *testing.T) {
	ctx := context.Background()
	pagination := model.DefaultPaginationParams()

	createFlexProject := func(t *testing.T, repo repository.Repository) model.Project {
		t.Helper()
		project, err := repo.CreateProject(ctx, testScope, model.Project{Name: "Website", Color: "#bf616a", FlexEnabled: true})
		require.NoError(t, err)
		require.True(t, project.FlexEnabled)
		require.NotNil(t, project.Flex)
		return project
	}
	// newTimeLogger logs consecutive timespans, each carrying one tag.
	newTimeLogger := func(t *testing.T, repo repository.Repository) func(d time.Duration, tagId uuid.UUID) model.Timespan {
		start := time.Date(2026, 9, 1, 9, 0, 0, 0, time.UTC)
		return func(d time.Duration, tagId uuid.UUID) model.Timespan {
			t.Helper()
			span, err := repo.CreateTimespan(ctx, testScope, model.Timespan{
				StartTime: start, EndTime: start.Add(d), TagIds: []uuid.UUID{tagId},
			})
			require.NoError(t, err)
			start = start.Add(d)
			return span
		}
	}

	run := func(t *testing.T, repoName string, newRepo func(t *testing.T) repository.Repository) {
		t.Run(repoName+"FlexTagsCreatedOnEnable", func(t *testing.T) {
			repo := newRepo(t)

			project := createFlexProject(t, repo)
			require.NotEqual(t, uuid.Nil, project.Flex.DepositTagId)
			require.NotEqual(t, uuid.Nil, project.Flex.WithdrawalTagId)
			require.NotEqual(t, project.Flex.DepositTagId, project.Flex.WithdrawalTagId)

			for kind, tagId := range map[model.TagOwnerKind]uuid.UUID{
				model.TagOwnerProjectFlexDeposit:    project.Flex.DepositTagId,
				model.TagOwnerProjectFlexWithdrawal: project.Flex.WithdrawalTagId,
			} {
				tag, err := repo.GetTag(ctx, testScope, tagId)
				require.NoError(t, err)
				require.Equal(t, "Website", tag.Name)
				require.Equal(t, "#bf616a", tag.Color)
				require.Equal(t, &model.TagOwner{Kind: kind, Id: project.Id}, tag.Owner)
				require.False(t, tag.Archived)
			}

			got, err := repo.GetProject(ctx, testScope, project.Id)
			require.NoError(t, err)
			require.True(t, got.FlexEnabled)
			require.Equal(t, project.Flex, got.Flex)

			plain, err := repo.CreateProject(ctx, testScope, model.Project{Name: "Shop", Color: "#ebcb8b"})
			require.NoError(t, err)
			require.False(t, plain.FlexEnabled)
			require.Nil(t, plain.Flex)
			got, err = repo.GetProject(ctx, testScope, plain.Id)
			require.NoError(t, err)
			require.Nil(t, got.Flex)

			// Enabling it on an existing project creates the tags then.
			plain.FlexEnabled = true
			enabled, err := repo.UpdateProject(ctx, testScope, plain)
			require.NoError(t, err)
			require.True(t, enabled.FlexEnabled)
			require.NotNil(t, enabled.Flex)
			tag, err := repo.GetTag(ctx, testScope, enabled.Flex.WithdrawalTagId)
			require.NoError(t, err)
			require.Equal(t, "Shop", tag.Name)

			page, err := repo.ListProjects(ctx, testScope, pagination)
			require.NoError(t, err)
			require.Len(t, page.Data, 2)
			for _, listed := range page.Data {
				require.True(t, listed.FlexEnabled)
				require.NotNil(t, listed.Flex)
			}
		})

		t.Run(repoName+"FlexToggleReusesTags", func(t *testing.T) {
			repo := newRepo(t)
			project := createFlexProject(t, repo)
			flex := *project.Flex

			project.FlexEnabled = false
			disabled, err := repo.UpdateProject(ctx, testScope, project)
			require.NoError(t, err)
			require.False(t, disabled.FlexEnabled)
			require.Equal(t, &flex, disabled.Flex)
			got, err := repo.GetProject(ctx, testScope, project.Id)
			require.NoError(t, err)
			require.False(t, got.FlexEnabled)
			require.Equal(t, &flex, got.Flex)
			for _, tagId := range []uuid.UUID{flex.DepositTagId, flex.WithdrawalTagId} {
				tag, err := repo.GetTag(ctx, testScope, tagId)
				require.NoError(t, err)
				require.True(t, tag.Archived)
			}

			project.FlexEnabled = true
			enabled, err := repo.UpdateProject(ctx, testScope, project)
			require.NoError(t, err)
			require.True(t, enabled.FlexEnabled)
			require.Equal(t, &flex, enabled.Flex)
			for _, tagId := range []uuid.UUID{flex.DepositTagId, flex.WithdrawalTagId} {
				tag, err := repo.GetTag(ctx, testScope, tagId)
				require.NoError(t, err)
				require.False(t, tag.Archived)
			}
		})

		t.Run(repoName+"FlexTagsFollowProjectWhileDisabled", func(t *testing.T) {
			repo := newRepo(t)
			project := createFlexProject(t, repo)

			project.FlexEnabled = false
			_, err := repo.UpdateProject(ctx, testScope, project)
			require.NoError(t, err)
			project.Name, project.Color = "Web site", "#a3be8c"
			_, err = repo.UpdateProject(ctx, testScope, project)
			require.NoError(t, err)

			for _, tagId := range []uuid.UUID{project.Flex.DepositTagId, project.Flex.WithdrawalTagId} {
				tag, err := repo.GetTag(ctx, testScope, tagId)
				require.NoError(t, err)
				require.Equal(t, "Web site", tag.Name)
				require.Equal(t, "#a3be8c", tag.Color)
			}
		})

		t.Run(repoName+"DisabledFlexTagsStayOnExistingTimespans", func(t *testing.T) {
			repo := newRepo(t)
			project := createFlexProject(t, repo)
			span := newTimeLogger(t, repo)(time.Hour, project.Flex.DepositTagId)

			project.FlexEnabled = false
			_, err := repo.UpdateProject(ctx, testScope, project)
			require.NoError(t, err)

			span.Name = "renamed"
			updated, err := repo.UpdateTimespan(ctx, testScope, span)
			require.NoError(t, err)
			require.Equal(t, []uuid.UUID{project.Flex.DepositTagId}, updated.TagIds)

			later := span.EndTime.Add(time.Hour)
			_, err = repo.CreateTimespan(ctx, testScope, model.Timespan{
				StartTime: later, EndTime: later.Add(time.Hour), TagIds: []uuid.UUID{project.Flex.DepositTagId},
			})
			require.ErrorIs(t, err, model.ErrInvalidReference)
		})

		t.Run(repoName+"FlexTagsOnlyOnTimespans", func(t *testing.T) {
			repo := newRepo(t)
			project := createFlexProject(t, repo)

			_, err := repo.CreateTask(ctx, testScope, model.Task{Name: "Launch", TagIds: []uuid.UUID{project.Flex.DepositTagId}})
			require.ErrorIs(t, err, model.ErrInvalidReference)
			_, err = repo.CreateProject(ctx, testScope, model.Project{
				Name: "Shop", Color: "#ebcb8b", TagIds: []uuid.UUID{project.Flex.DepositTagId},
			})
			require.ErrorIs(t, err, model.ErrInvalidReference)
			project.TagIds = []uuid.UUID{project.Flex.WithdrawalTagId}
			_, err = repo.UpdateProject(ctx, testScope, project)
			require.ErrorIs(t, err, model.ErrInvalidReference)
		})

		t.Run(repoName+"FlexTagsAreOwned", func(t *testing.T) {
			repo := newRepo(t)
			project := createFlexProject(t, repo)

			for _, tagId := range []uuid.UUID{project.Flex.DepositTagId, project.Flex.WithdrawalTagId} {
				_, err := repo.UpdateTag(ctx, testScope, model.Tag{Id: tagId, Name: "x", Color: "#000000"})
				require.ErrorIs(t, err, model.ErrInvalidArgument)
				require.ErrorIs(t, repo.DeleteTag(ctx, testScope, tagId), model.ErrInvalidArgument)
			}
		})

		t.Run(repoName+"DeleteCountsFlexTime", func(t *testing.T) {
			repo := newRepo(t)
			withTime := createFlexProject(t, repo)
			newTimeLogger(t, repo)(time.Hour, withTime.Flex.WithdrawalTagId)
			require.ErrorIs(t, repo.DeleteProject(ctx, testScope, withTime.Id), model.ErrConflict)

			empty := createFlexProject(t, repo)
			require.NoError(t, repo.DeleteProject(ctx, testScope, empty.Id))
			for _, tagId := range []uuid.UUID{empty.Flex.DepositTagId, empty.Flex.WithdrawalTagId} {
				_, err := repo.GetTag(ctx, testScope, tagId)
				require.ErrorIs(t, err, model.ErrNotFound)
			}
		})

		t.Run(repoName+"FlexTagsListUnderOwnKind", func(t *testing.T) {
			repo := newRepo(t)
			project := createFlexProject(t, repo)

			deposits, err := repo.ListTags(ctx, testScope, model.TagListParams{
				PaginationParams: pagination,
				Kinds:            []model.TagKind{model.TagKind(model.TagOwnerProjectFlexDeposit)},
			})
			require.NoError(t, err)
			require.Len(t, deposits.Data, 1)
			require.Equal(t, project.Flex.DepositTagId, deposits.Data[0].Id)
		})

		t.Run(repoName+"DepositCountsTowardProjectTime", func(t *testing.T) {
			repo := newRepo(t)
			project := createFlexProject(t, repo)
			logTime := newTimeLogger(t, repo)
			logTime(2*time.Hour, project.Flex.DepositTagId)
			logTime(time.Hour, project.Flex.WithdrawalTagId)

			total, err := repo.GetTotalDurationByTags(ctx, testScope, project.EffectiveTagIds())
			require.NoError(t, err)
			require.Equal(t, 2*time.Hour, total)
		})
	}

	run(t, "memory", func(t *testing.T) repository.Repository {
		return memory.NewMemoryStore()
	})

	run(t, "postgres", func(t *testing.T) repository.Repository {
		t.Parallel()
		pool := testutils.StartPostgresContainerWithMigrationsApplied(ctx, t)
		repo := postgres.NewPostgresStoreFromPool(pool)
		seedScopeUser(t, ctx, repo, testScope)
		return repo
	})
}
