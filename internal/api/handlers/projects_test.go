package handlers_test

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/larssonoliver/inundated/internal/api"
	"github.com/larssonoliver/inundated/internal/api/handlers"
	"github.com/larssonoliver/inundated/internal/model"
	"github.com/larssonoliver/inundated/internal/service"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestProjectHandler_CreateProject(t *testing.T) {
	tests := []struct {
		name     string
		createFn func(ctx context.Context, project model.Project) (model.Project, error)
		request  api.CreateProject
		want     api.Project
		wantErr  bool
	}{
		{
			name: "successful create",
			createFn: func(ctx context.Context, project model.Project) (model.Project, error) {
				project.Id = uuid.New()
				return project, nil
			},
			request: api.CreateProject{Name: "New Project", Color: "#123456"},
			want:    api.Project{Name: "New Project", Color: "#123456"},
			wantErr: false,
		},
		{
			name: "service error",
			createFn: func(ctx context.Context, project model.Project) (model.Project, error) {
				return model.Project{}, errors.New("service error")
			},
			request: api.CreateProject{Name: "Error Project", Color: "#654321"},
			want:    api.Project{},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := &service.ProjectServiceMock{
				CreateFn: tt.createFn,
			}

			ta := handlers.NewProjectHandler(svc)

			request := api.CreateProjectRequestObject{
				Body: &tt.request,
			}

			raw, gotErr := ta.CreateProject(context.Background(), request)

			if gotErr != nil {
				if !tt.wantErr {
					t.Errorf("CreateProject() failed: %v", gotErr)
				}
				return
			}
			if tt.wantErr {
				t.Fatal("CreateProject() succeeded unexpectedly")
			}

			got := raw.(api.CreateProject201JSONResponse)

			if tt.want.Name != got.Name || tt.want.Color != got.Color {
				t.Errorf("CreateProject() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestProjectHandler_DeleteProject(t *testing.T) {
	tests := []struct {
		name     string
		deleteFn func(ctx context.Context, id uuid.UUID) error
		request  uuid.UUID
		want     api.DeleteProjectResponseObject
		wantErr  bool
	}{
		{
			name: "successful delete",
			deleteFn: func(ctx context.Context, id uuid.UUID) error {
				return nil
			},
			request: uuid.New(),
			want:    api.DeleteProject204Response{},
		},
		{
			name: "not found",
			deleteFn: func(ctx context.Context, id uuid.UUID) error {
				return model.ErrNotFound
			},
			request: uuid.New(),
			want:    api.DeleteProject404Response{},
		},
		{
			name: "attributed time",
			deleteFn: func(ctx context.Context, id uuid.UUID) error {
				return model.ErrConflict
			},
			request: uuid.New(),
			want:    api.DeleteProject409Response{},
		},
		{
			name: "service error",
			deleteFn: func(ctx context.Context, id uuid.UUID) error {
				return errors.New("service error")
			},
			request: uuid.New(),
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := &service.ProjectServiceMock{
				DeleteFn: tt.deleteFn,
			}

			request := api.DeleteProjectRequestObject{
				ProjectId: tt.request,
			}

			ta := handlers.NewProjectHandler(svc)
			got, gotErr := ta.DeleteProject(context.Background(), request)

			if gotErr != nil {
				if !tt.wantErr {
					t.Errorf("DeleteProject() failed: %v", gotErr)
				}
				return
			}
			if tt.wantErr {
				t.Fatal("DeleteProject() succeeded unexpectedly")
			}
			if got != tt.want {
				t.Errorf("DeleteProject() = %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestProjectHandler_GetProject(t *testing.T) {
	duration := 2 * time.Hour
	ms := int(duration.Milliseconds())
	tests := []struct {
		name    string
		getFn   func(ctx context.Context, id uuid.UUID, i *service.ProjectServiceGetIncludes) (model.Project, error)
		request uuid.UUID
		include []string
		want    api.Project
		wantErr bool
	}{
		{
			name: "successful get",
			getFn: func(ctx context.Context, id uuid.UUID, i *service.ProjectServiceGetIncludes) (model.Project, error) {
				return model.Project{Id: id, Name: "Sample Project", Color: "#abcdef"}, nil
			},
			request: uuid.New(),
			want:    api.Project{Name: "Sample Project", Color: "#abcdef"},
			wantErr: false,
		},
		{
			name: "service error",
			getFn: func(ctx context.Context, id uuid.UUID, i *service.ProjectServiceGetIncludes) (model.Project, error) {
				return model.Project{}, errors.New("service error")
			},
			request: uuid.New(),
			want:    api.Project{},
			wantErr: true,
		},
		{
			name: "include totalTimeMs",
			getFn: func(ctx context.Context, id uuid.UUID, i *service.ProjectServiceGetIncludes) (model.Project, error) {
				return model.Project{Id: id, Name: "Sample Project", Color: "#abcdef", TotalTime: &duration}, nil
			},
			request: uuid.New(),
			include: []string{"totalTimeMs"},
			want:    api.Project{Name: "Sample Project", Color: "#abcdef", TotalTimeMs: &ms},
			wantErr: false,
		},
		{
			name: "include totalTimeMs without tags",
			getFn: func(ctx context.Context, id uuid.UUID, i *service.ProjectServiceGetIncludes) (model.Project, error) {
				return model.Project{Id: id, Name: "Sample Project", Color: "#abcdef", TotalTime: nil}, nil
			},
			request: uuid.New(),
			include: []string{"totalTimeMs"},
			want:    api.Project{Name: "Sample Project", Color: "#abcdef", TotalTimeMs: nil},
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := &service.ProjectServiceMock{
				GetFn: tt.getFn,
			}

			ta := handlers.NewProjectHandler(svc)

			request := api.GetProjectRequestObject{
				ProjectId: tt.request,
			}
			if len(tt.include) > 0 {
				request.Params.Include = &tt.include
			}

			got, gotErr := ta.GetProject(context.Background(), request)
			if tt.wantErr {
				require.Error(t, gotErr)
				return
			}
			require.NoError(t, gotErr)

			res := got.(api.GetProject200JSONResponse)
			require.Equal(t, tt.request, res.Id)
			require.Equal(t, tt.want.Name, res.Name)
			require.Equal(t, tt.want.Color, res.Color)
			require.Equal(t, tt.want.TimeBudgetHours, res.TimeBudgetHours)

			if tt.want.TotalTimeMs != nil {
				require.NotNil(t, res.TotalTimeMs)
				require.Equal(t, *tt.want.TotalTimeMs, *res.TotalTimeMs)
			}
		})
	}
}

func TestProjectHandler_ListProjects(t *testing.T) {
	project1 := model.Project{Id: uuid.New(), Name: "backend", Color: "#ff0000"}
	project2 := model.Project{Id: uuid.New(), Name: "frontend", Color: "#00ff00"}

	tests := []struct {
		name       string
		listFn     func(ctx context.Context, params model.PaginationParams) (model.Page[model.Project], error)
		initParams func() *api.ListProjectsParams
		wantData   []api.Project
		wantLimit  int
		wantTotal  int
		wantErr    bool
	}{
		{
			name: "success with multiple projects and no params",
			listFn: func(ctx context.Context, params model.PaginationParams) (model.Page[model.Project], error) {
				return model.Page[model.Project]{Data: []model.Project{project1, project2}, TotalCount: 2, Limit: params.Limit, Offset: params.Offset}, nil
			},
			initParams: func() *api.ListProjectsParams { return nil },
			wantData: []api.Project{
				{Id: project1.Id, Name: project1.Name, Color: project1.Color},
				{Id: project2.Id, Name: project2.Name, Color: project2.Color},
			},
			wantLimit: 25,
			wantTotal: 2,
		},
		{
			name: "success with pagination params",
			listFn: func(ctx context.Context, params model.PaginationParams) (model.Page[model.Project], error) {
				require.Equal(t, 10, params.Limit)
				require.Equal(t, 0, params.Offset)
				return model.Page[model.Project]{Data: []model.Project{project1, project2}, TotalCount: 2, Limit: params.Limit, Offset: params.Offset}, nil
			},
			initParams: func() *api.ListProjectsParams {
				return &api.ListProjectsParams{Limit: ptrLimit(10), Offset: ptrOffset(0)}
			},
			wantData: []api.Project{
				{Id: project1.Id, Name: project1.Name, Color: project1.Color},
				{Id: project2.Id, Name: project2.Name, Color: project2.Color},
			},
			wantLimit: 10,
			wantTotal: 2,
		},
		{
			name: "success with offset",
			listFn: func(ctx context.Context, params model.PaginationParams) (model.Page[model.Project], error) {
				require.Equal(t, 25, params.Limit)
				require.Equal(t, 1, params.Offset)
				return model.Page[model.Project]{Data: []model.Project{project2}, TotalCount: 2, Limit: params.Limit, Offset: params.Offset}, nil
			},
			initParams: func() *api.ListProjectsParams {
				return &api.ListProjectsParams{Offset: ptrOffset(1)}
			},
			wantData:  []api.Project{{Id: project2.Id, Name: project2.Name, Color: project2.Color}},
			wantLimit: 25,
			wantTotal: 2,
		},
		{
			name: "success with empty list",
			listFn: func(ctx context.Context, params model.PaginationParams) (model.Page[model.Project], error) {
				return model.Page[model.Project]{Data: []model.Project{}, TotalCount: 0, Limit: params.Limit, Offset: params.Offset}, nil
			},
			initParams: func() *api.ListProjectsParams { return nil },
			wantData:   []api.Project{},
			wantLimit:  25,
			wantTotal:  0,
		},
		{
			name: "limit too low returns 400",
			listFn: func(ctx context.Context, params model.PaginationParams) (model.Page[model.Project], error) {
				t.Fatal("service should not be called")
				return model.Page[model.Project]{}, nil
			},
			initParams: func() *api.ListProjectsParams {
				return &api.ListProjectsParams{Limit: ptrLimit(0)}
			},
			wantErr: false, // handler returns 400, not an error
		},
		{
			name: "limit too high returns 400",
			listFn: func(ctx context.Context, params model.PaginationParams) (model.Page[model.Project], error) {
				t.Fatal("service should not be called")
				return model.Page[model.Project]{}, nil
			},
			initParams: func() *api.ListProjectsParams {
				return &api.ListProjectsParams{Limit: ptrLimit(101)}
			},
			wantErr: false,
		},
		{
			name: "negative offset returns 400",
			listFn: func(ctx context.Context, params model.PaginationParams) (model.Page[model.Project], error) {
				t.Fatal("service should not be called")
				return model.Page[model.Project]{}, nil
			},
			initParams: func() *api.ListProjectsParams {
				return &api.ListProjectsParams{Offset: ptrOffset(-1)}
			},
			wantErr: false,
		},
		{
			name: "service returns error",
			listFn: func(ctx context.Context, params model.PaginationParams) (model.Page[model.Project], error) {
				return model.Page[model.Project]{}, errors.New("database unavailable")
			},
			initParams: func() *api.ListProjectsParams { return nil },
			wantErr:    true,
		},
		{
			name: "includeArchived forwarded to service",
			listFn: func(ctx context.Context, params model.PaginationParams) (model.Page[model.Project], error) {
				require.True(t, params.IncludeArchived)
				return model.Page[model.Project]{Data: []model.Project{}, TotalCount: 0, Limit: params.Limit, Offset: params.Offset}, nil
			},
			initParams: func() *api.ListProjectsParams {
				include := true
				return &api.ListProjectsParams{IncludeArchived: &include}
			},
			wantData:  []api.Project{},
			wantLimit: 25,
			wantTotal: 0,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := &service.ProjectServiceMock{ListFn: tt.listFn}
			ta := handlers.NewProjectHandler(svc)
			params := tt.initParams()
			request := api.ListProjectsRequestObject{}
			if params != nil {
				request.Params = *params
			}

			got, gotErr := ta.ListProjects(context.Background(), request)
			if tt.wantErr {
				require.Error(t, gotErr)
				return
			}
			require.NoError(t, gotErr)

			// 400 cases
			if _, ok := got.(api.ListProjects400Response); ok {
				return
			}

			res := got.(api.ListProjects200JSONResponse)
			require.Len(t, res.Data, len(tt.wantData))
			require.Equal(t, tt.wantLimit, res.Pagination.Limit)
			require.Equal(t, tt.wantTotal, res.Pagination.Total)
			for i, project := range res.Data {
				require.NotEqual(t, uuid.Nil, project.Id)
				require.Equal(t, tt.wantData[i].Name, project.Name)
				require.Equal(t, tt.wantData[i].Color, project.Color)
			}
		})
	}
}

func TestProjectHandler_UpdateProject(t *testing.T) {
	existingID := uuid.New()
	name := "existing-project"
	color := "#ffffff"
	newName := "updated-project"
	tagId := uuid.New()

	tests := []struct {
		name      string
		getFn     func(ctx context.Context, id uuid.UUID, i *service.ProjectServiceGetIncludes) (model.Project, error)
		updateFn  func(ctx context.Context, project model.Project) (model.Project, error)
		requestId uuid.UUID
		request   api.UpdateProject
		want      api.Project
		wantErr   bool
	}{
		{
			name:      "successfully updates project",
			requestId: existingID,
			request: api.UpdateProject{
				Name:   &name,
				Color:  &color,
				TagIds: &[]uuid.UUID{},
			},
			getFn: func(ctx context.Context, id uuid.UUID, i *service.ProjectServiceGetIncludes) (model.Project, error) {
				return model.Project{Id: id, Name: "old-name", Color: "#000000", TagIds: []uuid.UUID{tagId}}, nil
			},
			updateFn: func(ctx context.Context, project model.Project) (model.Project, error) {
				return project, nil
			},
			want: api.Project{
				Id:     existingID,
				Name:   name,
				Color:  color,
				TagIds: nil,
			},
			wantErr: false,
		},
		{
			name:      "service returns generic error",
			requestId: existingID,
			request: api.UpdateProject{
				Name:  &name,
				Color: &color,
			},
			getFn: func(ctx context.Context, id uuid.UUID, i *service.ProjectServiceGetIncludes) (model.Project, error) {
				return model.Project{Id: id, Name: "old-name", Color: "#000000"}, nil
			},
			updateFn: func(ctx context.Context, project model.Project) (model.Project, error) {
				return model.Project{}, errors.New("database down")
			},
			wantErr: true,
		},
		{
			name:      "update only name",
			requestId: existingID,
			request: api.UpdateProject{
				Name: &newName,
			},
			getFn: func(ctx context.Context, id uuid.UUID, i *service.ProjectServiceGetIncludes) (model.Project, error) {
				return model.Project{Id: id, Name: "old-name", Color: "#000000"}, nil
			},
			updateFn: func(ctx context.Context, project model.Project) (model.Project, error) {
				return project, nil
			},
			want: api.Project{
				Id:    existingID,
				Name:  newName,
				Color: "#000000",
			},
		},
		{
			name:      "archives a project",
			requestId: existingID,
			request: api.UpdateProject{
				Archived: boolPtr(true),
			},
			getFn: func(ctx context.Context, id uuid.UUID, i *service.ProjectServiceGetIncludes) (model.Project, error) {
				return model.Project{Id: id, Name: name, Color: color}, nil
			},
			updateFn: func(ctx context.Context, project model.Project) (model.Project, error) {
				require.True(t, project.Archived)
				return project, nil
			},
			want: api.Project{
				Id:       existingID,
				Name:     name,
				Color:    color,
				Archived: true,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := &service.ProjectServiceMock{
				UpdateFn: tt.updateFn,
				GetFn:    tt.getFn,
			}
			ta := handlers.NewProjectHandler(svc)
			request := api.UpdateProjectRequestObject{
				ProjectId: tt.requestId,
				Body:      &tt.request,
			}

			got, gotErr := ta.UpdateProject(context.Background(), request)
			if gotErr != nil {
				if !tt.wantErr {
					t.Errorf("UpdateProject() failed: %v", gotErr)
				}
				return
			}
			if tt.wantErr {
				t.Fatal("UpdateProject() succeeded unexpectedly")
			}
			res := got.(api.UpdateProject200JSONResponse)
			if res.Id == uuid.Nil || res.Name != tt.want.Name || res.Color != tt.want.Color || res.Archived != tt.want.Archived {
				t.Errorf("UpdateProject() = %v, want %v", got, tt.want)
			}
			if tt.want.TagIds == nil && res.TagIds != nil && len(*res.TagIds) != 0 {
				t.Errorf("UpdateProject() TagIds = %v, want %v", res.TagIds, tt.want.TagIds)
			}
			if tt.want.TagIds != nil {
				if res.TagIds == nil || len(*res.TagIds) != len(*tt.want.TagIds) {
					t.Errorf("UpdateProject() TagIds = %v, want %v", res.TagIds, tt.want.TagIds)
				}
			}
		})
	}
}

func TestProjectHandler_GetProjectStats(t *testing.T) {
	projectID := uuid.New()
	base := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	intervalRaw := api.Interval("2024-01-01T00:00:00Z/2024-01-01T02:00:00Z")
	granularityRaw := api.Granularity("PT1H")
	timezoneRaw := api.Timezone("UTC")

	tests := []struct {
		name       string
		getStatsFn func(ctx context.Context, input service.GetProjectStatsInput) (model.ProjectStats, error)
		wantStatus int
		wantErr    bool
		wantErrMsg string
	}{
		{
			name: "success",
			getStatsFn: func(ctx context.Context, input service.GetProjectStatsInput) (model.ProjectStats, error) {
				require.Equal(t, projectID, input.ProjectID)
				require.Equal(t, model.StatsMetricTimeSpent, input.Metric)
				require.NotNil(t, input.IntervalRaw)
				require.Equal(t, string(intervalRaw), *input.IntervalRaw)
				return model.ProjectStats{
					ProjectID:   projectID,
					Metric:      model.StatsMetricTimeSpent,
					Interval:    model.BucketRange{Start: base, End: base.Add(2 * time.Hour)},
					Granularity: "PT1H",
					Unit:        "seconds",
					Series: []model.BucketValue{
						{Bucket: model.BucketRange{Start: base, End: base.Add(1 * time.Hour)}, Value: 1800},
						{Bucket: model.BucketRange{Start: base.Add(1 * time.Hour), End: base.Add(2 * time.Hour)}, Value: 3600},
					},
				}, nil
			},
			wantStatus: 200,
		},
		{
			name: "invalid argument",
			getStatsFn: func(ctx context.Context, input service.GetProjectStatsInput) (model.ProjectStats, error) {
				return model.ProjectStats{}, model.ErrInvalidArgument
			},
			wantStatus: 400,
		},
		{
			name: "not found",
			getStatsFn: func(ctx context.Context, input service.GetProjectStatsInput) (model.ProjectStats, error) {
				return model.ProjectStats{}, model.ErrNotFound
			},
			wantStatus: 404,
		},
		{
			name: "unprocessable",
			getStatsFn: func(ctx context.Context, input service.GetProjectStatsInput) (model.ProjectStats, error) {
				return model.ProjectStats{}, model.ErrUnprocessable
			},
			wantStatus: 422,
		},
		{
			name: "service error",
			getStatsFn: func(ctx context.Context, input service.GetProjectStatsInput) (model.ProjectStats, error) {
				return model.ProjectStats{}, errors.New("service error")
			},
			wantErr:    true,
			wantErrMsg: "internal server error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := &service.ProjectServiceMock{
				GetStatsFn: tt.getStatsFn,
			}

			h := handlers.NewProjectHandler(svc)
			request := api.GetProjectStatsRequestObject{
				ProjectId: projectID,
				Params: api.GetProjectStatsParams{
					Metric:      api.TimeSpent,
					Interval:    &intervalRaw,
					Granularity: &granularityRaw,
					Timezone:    &timezoneRaw,
				},
			}

			got, err := h.GetProjectStats(context.Background(), request)
			if tt.wantErr {
				require.Error(t, err)
				if tt.wantErrMsg != "" {
					require.EqualError(t, err, tt.wantErrMsg)
				}
				return
			}
			require.NoError(t, err)

			switch tt.wantStatus {
			case 200:
				res, ok := got.(api.GetProjectStats200JSONResponse)
				require.True(t, ok)
				require.Equal(t, projectID, res.ProjectId)
				require.Equal(t, api.TimeSpent, res.Metric)
				require.Equal(t, "2024-01-01T00:00:00Z/2024-01-01T02:00:00Z", res.Interval)
				require.Equal(t, "PT1H", res.Granularity)
				require.Equal(t, "seconds", res.Unit)
				require.Len(t, res.Series, 2)
			case 400:
				_, ok := got.(api.GetProjectStats400Response)
				require.True(t, ok)
			case 404:
				_, ok := got.(api.GetProjectStats404Response)
				require.True(t, ok)
			case 422:
				_, ok := got.(api.GetProjectStats422Response)
				require.True(t, ok)
			default:
				t.Fatalf("unexpected status expectation: %d", tt.wantStatus)
			}
		})
	}
}

func TestProjectHandler_InvalidReferenceMapsTo400(t *testing.T) {
	// A tag id that isn't the caller's (or doesn't exist) surfaces from the
	// repository as a wrapped model.ErrInvalidReference. That is bad client
	// input, not a server fault: it must map to 400 and must not leak the
	// wrapped error string to the client.
	invalidRef := fmt.Errorf("CreateProject: %w", model.ErrInvalidReference)

	t.Run("CreateProject", func(t *testing.T) {
		h := handlers.NewProjectHandler(&service.ProjectServiceMock{
			CreateFn: func(context.Context, model.Project) (model.Project, error) {
				return model.Project{}, invalidRef
			},
		})
		got, err := h.CreateProject(context.Background(), api.CreateProjectRequestObject{
			Body: &api.CreateProject{Name: "p", Color: "#123456", TagIds: &[]uuid.UUID{uuid.New()}},
		})
		require.NoError(t, err)
		assert.IsType(t, api.CreateProject400Response{}, got)
	})

	t.Run("UpdateProject", func(t *testing.T) {
		existing := model.Project{Id: uuid.New(), Name: "p", Color: "#123456"}
		h := handlers.NewProjectHandler(&service.ProjectServiceMock{
			GetFn: func(context.Context, uuid.UUID, *service.ProjectServiceGetIncludes) (model.Project, error) {
				return existing, nil
			},
			UpdateFn: func(context.Context, model.Project) (model.Project, error) {
				return model.Project{}, invalidRef
			},
		})
		got, err := h.UpdateProject(context.Background(), api.UpdateProjectRequestObject{
			ProjectId: existing.Id,
			Body:      &api.UpdateProject{TagIds: &[]uuid.UUID{uuid.New()}},
		})
		require.NoError(t, err)
		assert.IsType(t, api.UpdateProject400Response{}, got)
	})
}

func TestProjectHandler_FlexCreatePassesFlexEnabled(t *testing.T) {
	var created model.Project
	svc := &service.ProjectServiceMock{
		CreateFn: func(ctx context.Context, project model.Project) (model.Project, error) {
			created = project
			return project, nil
		},
	}
	flexEnabled := true

	_, err := handlers.NewProjectHandler(svc).CreateProject(context.Background(), api.CreateProjectRequestObject{
		Body: &api.CreateProject{Name: "Flex", Color: "#123456", FlexEnabled: &flexEnabled},
	})

	require.NoError(t, err)
	require.True(t, created.FlexEnabled)
}

func TestProjectHandler_FlexUpdateIsPatch(t *testing.T) {
	var updated model.Project
	svc := &service.ProjectServiceMock{
		GetFn: func(ctx context.Context, id uuid.UUID, i *service.ProjectServiceGetIncludes) (model.Project, error) {
			return model.Project{Id: id, Name: "Flex", Color: "#123456", FlexEnabled: true}, nil
		},
		UpdateFn: func(ctx context.Context, project model.Project) (model.Project, error) {
			updated = project
			return project, nil
		},
	}
	handler := handlers.NewProjectHandler(svc)
	newName := "Renamed"
	disabled := false

	_, err := handler.UpdateProject(context.Background(), api.UpdateProjectRequestObject{
		ProjectId: uuid.New(),
		Body:      &api.UpdateProject{Name: &newName},
	})
	require.NoError(t, err)
	require.True(t, updated.FlexEnabled)

	_, err = handler.UpdateProject(context.Background(), api.UpdateProjectRequestObject{
		ProjectId: uuid.New(),
		Body:      &api.UpdateProject{FlexEnabled: &disabled},
	})
	require.NoError(t, err)
	require.False(t, updated.FlexEnabled)
}

func TestProjectHandler_FlexMapping(t *testing.T) {
	depositTagId := uuid.New()
	withdrawalTagId := uuid.New()
	balance := -2 * time.Hour
	var gotIncludes *service.ProjectServiceGetIncludes
	svc := &service.ProjectServiceMock{
		GetFn: func(ctx context.Context, id uuid.UUID, i *service.ProjectServiceGetIncludes) (model.Project, error) {
			gotIncludes = i
			return model.Project{
				Id:          id,
				Name:        "Flex",
				Color:       "#123456",
				FlexEnabled: true,
				Flex: &model.ProjectFlex{
					DepositTagId:    depositTagId,
					WithdrawalTagId: withdrawalTagId,
					Balance:         &balance,
				},
			}, nil
		},
	}
	handler := handlers.NewProjectHandler(svc)

	withoutInclude, err := handler.GetProject(context.Background(), api.GetProjectRequestObject{ProjectId: uuid.New()})
	require.NoError(t, err)
	got := withoutInclude.(api.GetProject200JSONResponse)
	require.True(t, got.FlexEnabled)
	require.Equal(t, &depositTagId, got.FlexDepositTagId)
	require.Equal(t, &withdrawalTagId, got.FlexWithdrawalTagId)

	include := []string{"flexBalanceMs"}
	withInclude, err := handler.GetProject(context.Background(), api.GetProjectRequestObject{
		ProjectId: uuid.New(),
		Params:    api.GetProjectParams{Include: &include},
	})
	require.NoError(t, err)
	require.True(t, gotIncludes.FlexBalance)
	got = withInclude.(api.GetProject200JSONResponse)
	require.NotNil(t, got.FlexBalanceMs)
	require.Equal(t, -7200000, *got.FlexBalanceMs)
}
