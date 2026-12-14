package e2e_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestProject_CRUD(t *testing.T) {
	ctx := context.Background()
	client := newClient()

	hours := 5.0

	uuids := []uuid.UUID{}
	for i := range 2 {
		resp, err := client.CreateTagWithResponse(ctx, CreateTagJSONRequestBody{
			Name:  fmt.Sprintf("Tag %d", i+1),
			Color: "#123456",
		})
		require.NoError(t, err)
		uuids = append(uuids, resp.JSON201.Id)
	}

	// CREATE
	createResp, err := client.CreateProjectWithResponse(ctx, CreateProjectJSONRequestBody{
		Name:            "Test Project",
		Color:           "#FF5733",
		TimeBudgetHours: &hours,
		TagIds:          &uuids,
	})
	require.NoError(t, err)
	require.Equal(t, 201, createResp.StatusCode())

	projectId := createResp.JSON201.Id

	// READ
	getResp, err := client.GetProjectWithResponse(ctx, projectId, nil)
	require.NoError(t, err)
	require.Equal(t, 200, getResp.StatusCode())
	require.Equal(t, "Test Project", getResp.JSON200.Name)
	require.Equal(t, "#FF5733", getResp.JSON200.Color)
	require.Equal(t, hours, *getResp.JSON200.TimeBudgetHours)
	require.Len(t, *getResp.JSON200.TagIds, len(uuids))
	require.ElementsMatch(t, uuids, *getResp.JSON200.TagIds)

	// UPDATE
	updateResp, err := client.UpdateProjectWithResponse(ctx, projectId, UpdateProjectJSONRequestBody{
		Name: ptr("Updated Test Project"),
	})
	require.NoError(t, err)
	require.Equal(t, 200, updateResp.StatusCode())

	// LIST
	listResp, err := client.ListProjectsWithResponse(ctx, nil)
	require.NoError(t, err)
	require.Equal(t, 200, listResp.StatusCode())
	require.GreaterOrEqual(t, len(listResp.JSON200.Data), 1)

	// DELETE
	deleteResp, err := client.DeleteProjectWithResponse(ctx, projectId)
	require.NoError(t, err)
	require.Equal(t, 204, deleteResp.StatusCode())

	// VERIFY DELETION
	getRespAfterDelete, err := client.GetProjectWithResponse(ctx, projectId, nil)
	require.NoError(t, err)
	require.Equal(t, 404, getRespAfterDelete.StatusCode())
}

func TestProject_Create_InvalidInput(t *testing.T) {
	ctx := context.Background()
	client := newClient()

	resp, err := client.CreateProjectWithResponse(ctx, CreateProjectJSONRequestBody{
		Name: "",
	})
	require.NoError(t, err)
	require.Equal(t, 400, resp.StatusCode())
}

func TestProject_List_Pagination(t *testing.T) {
	ctx := context.Background()
	client := newClient()

	// Test pagination with default parameters (no params passed)
	defaultResp, err := client.ListProjectsWithResponse(ctx, nil)
	require.NoError(t, err)
	require.Equal(t, 200, defaultResp.StatusCode())
	require.NotNil(t, defaultResp.JSON200)

	// Verify response structure
	resp := defaultResp.JSON200
	require.NotNil(t, resp.Data)
	require.NotNil(t, resp.Pagination)

	// Verify pagination metadata exists
	require.GreaterOrEqual(t, resp.Pagination.Limit, 1)
	require.GreaterOrEqual(t, resp.Pagination.Offset, 0)
	require.GreaterOrEqual(t, resp.Pagination.Total, 0)

	// Test pagination with explicit limit and offset parameters
	limit := Limit(10)
	offset := Offset(0)
	paramsResp, err := client.ListProjectsWithResponse(ctx, &ListProjectsParams{
		Limit:  &limit,
		Offset: &offset,
	})
	require.NoError(t, err)
	require.Equal(t, 200, paramsResp.StatusCode())
	require.NotNil(t, paramsResp.JSON200)

	// Verify pagination parameters are respected
	paramsData := paramsResp.JSON200
	require.Equal(t, int(limit), paramsData.Pagination.Limit)
	require.Equal(t, int(offset), paramsData.Pagination.Offset)
	require.LessOrEqual(t, len(paramsData.Data), int(limit))
}

func TestProject_HugeTimeBudgetIsRejected(t *testing.T) {
	ctx := context.Background()
	client := newClient()
	huge := 1e7

	createResp, err := client.CreateProjectWithResponse(ctx, CreateProjectJSONRequestBody{
		Name: "huge", Color: "#FF5733", TimeBudgetHours: &huge,
	})
	require.NoError(t, err)
	require.Equal(t, 400, createResp.StatusCode())

	createResp, err = client.CreateProjectWithResponse(ctx, CreateProjectJSONRequestBody{Name: "fine", Color: "#FF5733"})
	require.NoError(t, err)
	require.Equal(t, 201, createResp.StatusCode())
	updateResp, err := client.UpdateProjectWithResponse(ctx, createResp.JSON201.Id, UpdateProjectJSONRequestBody{TimeBudgetHours: &huge})
	require.NoError(t, err)
	require.Equal(t, 400, updateResp.StatusCode())
}

func TestProject_FlexAccount(t *testing.T) {
	ctx := context.Background()
	client := newClient()

	flexEnabled := true
	createResp, err := client.CreateProjectWithResponse(ctx, CreateProjectJSONRequestBody{
		Name:        "Flex Project",
		Color:       "#123456",
		FlexEnabled: &flexEnabled,
	})
	require.NoError(t, err)
	require.Equal(t, 201, createResp.StatusCode())
	project := createResp.JSON201
	require.True(t, project.FlexEnabled)
	require.NotNil(t, project.FlexDepositTagId)
	require.NotNil(t, project.FlexWithdrawalTagId)

	start := time.Now().Add(-24 * time.Hour)
	createTimespan := func(duration time.Duration, tagIds ...uuid.UUID) int {
		resp, err := client.CreateTimespanWithResponse(ctx, CreateTimespanJSONRequestBody{
			StartTime: start,
			EndTime:   start.Add(duration),
			TagIds:    &tagIds,
		})
		require.NoError(t, err)
		return resp.StatusCode()
	}
	require.Equal(t, 201, createTimespan(2*time.Hour, *project.FlexDepositTagId))
	require.Equal(t, 201, createTimespan(time.Hour, *project.FlexWithdrawalTagId))

	getBalance := func() *GetProjectResponse {
		resp, err := client.GetProjectWithResponse(ctx, project.Id, &GetProjectParams{
			Include: &ProjectIncludeQuery{"totalTimeMs", "flexBalanceMs"},
		})
		require.NoError(t, err)
		require.Equal(t, 200, resp.StatusCode())
		return resp
	}
	plain, err := client.GetProjectWithResponse(ctx, project.Id, &GetProjectParams{})
	require.NoError(t, err)
	require.Equal(t, 200, plain.StatusCode())
	require.Nil(t, plain.JSON200.FlexBalanceMs)

	got := getBalance().JSON200
	require.NotNil(t, got.TotalTimeMs)
	require.Equal(t, 7200000, *got.TotalTimeMs)
	require.NotNil(t, got.FlexBalanceMs)
	require.Equal(t, 3600000, *got.FlexBalanceMs)

	for _, enabled := range []bool{false, true} {
		resp, err := client.UpdateProjectWithResponse(ctx, project.Id, UpdateProjectJSONRequestBody{FlexEnabled: &enabled})
		require.NoError(t, err)
		require.Equal(t, 200, resp.StatusCode())
		require.Equal(t, enabled, resp.JSON200.FlexEnabled)
		require.Equal(t, project.FlexDepositTagId, resp.JSON200.FlexDepositTagId)
		require.Equal(t, project.FlexWithdrawalTagId, resp.JSON200.FlexWithdrawalTagId)

		got = getBalance().JSON200
		require.NotNil(t, got.FlexBalanceMs)
		require.Equal(t, 3600000, *got.FlexBalanceMs)
	}

	require.Equal(t, 400, createTimespan(time.Hour, *project.FlexDepositTagId, *project.FlexWithdrawalTagId))
}
