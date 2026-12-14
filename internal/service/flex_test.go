package service_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/larssonoliver/inundated/internal/model"
	"github.com/larssonoliver/inundated/internal/repository/memory"
	"github.com/larssonoliver/inundated/internal/service"
	"github.com/stretchr/testify/require"
)

func createFlexProject(t *testing.T, store *memory.MemoryStore) model.Project {
	t.Helper()
	project, err := store.CreateProject(context.Background(), model.UnownedScope(), model.Project{
		Id: uuid.New(), Name: "Flex " + uuid.NewString(), Color: "#abcdef", FlexEnabled: true,
	})
	require.NoError(t, err)
	require.NotNil(t, project.Flex)
	return project
}

func createTimespanWithTags(t *testing.T, store *memory.MemoryStore, duration time.Duration, tagIds ...uuid.UUID) {
	t.Helper()
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	_, err := store.CreateTimespan(context.Background(), model.UnownedScope(), model.Timespan{
		Id: uuid.New(), StartTime: start, EndTime: start.Add(duration), TagIds: tagIds,
	})
	require.NoError(t, err)
}

func TestGetProjectFlexBalance(t *testing.T) {
	ctx := context.Background()
	store := memory.NewMemoryStore()
	project := createFlexProject(t, store)
	createTimespanWithTags(t, store, time.Hour, project.Flex.DepositTagId)
	createTimespanWithTags(t, store, 3*time.Hour, project.Flex.WithdrawalTagId)
	svc := service.NewService(store)

	got, err := svc.GetProject(ctx, project.Id, &service.ProjectServiceGetIncludes{FlexBalance: true})
	require.NoError(t, err)
	require.NotNil(t, got.Flex.Balance)
	require.Equal(t, -2*time.Hour, *got.Flex.Balance)

	got, err = svc.GetProject(ctx, project.Id, nil)
	require.NoError(t, err)
	require.Nil(t, got.Flex.Balance)
}

func TestGetProjectFlexBalanceWhileDisabled(t *testing.T) {
	ctx := context.Background()
	store := memory.NewMemoryStore()
	project := createFlexProject(t, store)
	createTimespanWithTags(t, store, time.Hour, project.Flex.DepositTagId)
	project.FlexEnabled = false
	_, err := store.UpdateProject(ctx, model.UnownedScope(), project)
	require.NoError(t, err)

	got, err := service.NewService(store).GetProject(ctx, project.Id, &service.ProjectServiceGetIncludes{FlexBalance: true})

	require.NoError(t, err)
	require.NotNil(t, got.Flex.Balance)
	require.Equal(t, time.Hour, *got.Flex.Balance)
}

func TestTimespanRejectsBothFlexTags(t *testing.T) {
	ctx := context.Background()
	store := memory.NewMemoryStore()
	projectA := createFlexProject(t, store)
	projectB := createFlexProject(t, store)
	svc := service.NewService(store)
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	timespanWith := func(tagIds ...uuid.UUID) model.Timespan {
		return model.Timespan{StartTime: start, EndTime: start.Add(time.Hour), TagIds: tagIds}
	}

	_, err := svc.CreateTimespan(ctx, timespanWith(projectA.Flex.DepositTagId, projectA.Flex.WithdrawalTagId))
	require.ErrorIs(t, err, model.ErrInvalidArgument)

	_, err = svc.CreateTimespan(ctx, timespanWith(projectA.Flex.DepositTagId, projectB.Flex.WithdrawalTagId))
	require.NoError(t, err)

	created, err := svc.CreateTimespan(ctx, timespanWith(projectA.Flex.DepositTagId))
	require.NoError(t, err)
	created.TagIds = []uuid.UUID{projectA.Flex.DepositTagId, projectA.Flex.WithdrawalTagId}
	_, err = svc.UpdateTimespan(ctx, created)
	require.ErrorIs(t, err, model.ErrInvalidArgument)
}
