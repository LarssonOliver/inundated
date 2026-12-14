package handlers

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/larssonoliver/inundated/internal/api"
	"github.com/larssonoliver/inundated/internal/model"
	"github.com/larssonoliver/inundated/internal/service"
	"github.com/larssonoliver/inundated/internal/utils"
)

type ProjectHandler struct {
	svc service.ProjectService
}

var _ api.ProjectHandler = (*ProjectHandler)(nil)
var errInternalServer = errors.New("internal server error")

func NewProjectHandler(svc service.ProjectService) *ProjectHandler {
	return &ProjectHandler{
		svc,
	}
}

// CreateProject implements [api.ProjectHandler].
func (p *ProjectHandler) CreateProject(ctx context.Context, request api.CreateProjectRequestObject) (api.CreateProjectResponseObject, error) {
	project := model.Project{
		Name:  request.Body.Name,
		Color: request.Body.Color,
	}

	if request.Body.TimeBudgetHours != nil {
		budget, err := utils.FloatHoursToDuration(request.Body.TimeBudgetHours)
		if err != nil {
			return api.CreateProject400Response{}, nil
		}
		project.TimeBudget = budget
	}

	if request.Body.TagIds != nil {
		project.TagIds = *request.Body.TagIds
	}

	if request.Body.FlexEnabled != nil {
		project.FlexEnabled = *request.Body.FlexEnabled
	}

	reply, err := p.svc.CreateProject(ctx, project)

	if errors.Is(err, model.ErrInvalidArgument) || errors.Is(err, model.ErrInvalidReference) {
		return api.CreateProject400Response{}, nil
	} else if err != nil {
		return nil, err
	}

	return api.CreateProject201JSONResponse(projectToAPI(reply)), nil
}

// DeleteProject implements [api.ProjectHandler].
func (p *ProjectHandler) DeleteProject(ctx context.Context, request api.DeleteProjectRequestObject) (api.DeleteProjectResponseObject, error) {
	err := p.svc.DeleteProject(ctx, request.ProjectId)

	if errors.Is(err, model.ErrNotFound) {
		return api.DeleteProject404Response{}, nil
	} else if errors.Is(err, model.ErrConflict) {
		return api.DeleteProject409Response{}, nil
	} else if err != nil {
		return nil, err
	}

	return api.DeleteProject204Response{}, nil
}

// GetProject implements [api.ProjectHandler].
func (p *ProjectHandler) GetProject(ctx context.Context, request api.GetProjectRequestObject) (api.GetProjectResponseObject, error) {
	includes := service.ProjectServiceGetIncludes{
		TotalTime:   hasInclude(request.Params.Include, api.GetProjectParamsIncludeTotalTimeMs),
		TaskTime:    hasInclude(request.Params.Include, api.GetProjectParamsIncludeTaskTimeMs),
		FlexBalance: hasInclude(request.Params.Include, api.GetProjectParamsIncludeFlexBalanceMs),
	}

	reply, err := p.svc.GetProject(ctx, request.ProjectId, &includes)

	if errors.Is(err, model.ErrNotFound) {
		return api.GetProject404Response{}, nil
	} else if err != nil {
		return nil, err
	}

	apiProject := projectToAPI(reply)

	if includes.TotalTime && reply.TotalTime != nil {
		TotalTimeMs := int(reply.TotalTime.Milliseconds())
		apiProject.TotalTimeMs = &TotalTimeMs
	}

	if includes.TaskTime && reply.TaskTime != nil {
		taskTimeMs := int(reply.TaskTime.Milliseconds())
		apiProject.TaskTimeMs = &taskTimeMs
	}

	if includes.FlexBalance && reply.Flex != nil && reply.Flex.Balance != nil {
		flexBalanceMs := int(reply.Flex.Balance.Milliseconds())
		apiProject.FlexBalanceMs = &flexBalanceMs
	}

	return api.GetProject200JSONResponse(apiProject), nil
}

// ListProjects implements [api.ProjectHandler].
func (p *ProjectHandler) ListProjects(ctx context.Context, request api.ListProjectsRequestObject) (api.ListProjectsResponseObject, error) {
	paginationParams, ok := parsePagination(request.Params.Limit, request.Params.Offset)
	if !ok {
		return api.ListProjects400Response{}, nil
	}

	if request.Params.IncludeArchived != nil {
		paginationParams.IncludeArchived = *request.Params.IncludeArchived
	}

	page, err := p.svc.ListProjects(ctx, paginationParams)

	if err != nil {
		return nil, err
	}

	apiProjects := make([]api.Project, 0, len(page.Data))
	for _, project := range page.Data {
		apiProjects = append(apiProjects, projectToAPI(project))
	}

	response := api.PaginatedProjects{
		Data: apiProjects,
		Pagination: api.PaginationDetails{
			Limit:  page.Limit,
			Offset: page.Offset,
			Total:  page.TotalCount,
		},
	}

	return api.ListProjects200JSONResponse(response), nil
}

// UpdateProject implements [api.ProjectHandler].
func (p *ProjectHandler) UpdateProject(ctx context.Context, request api.UpdateProjectRequestObject) (api.UpdateProjectResponseObject, error) {
	project, err := p.svc.GetProject(ctx, request.ProjectId, nil)

	if errors.Is(err, model.ErrNotFound) {
		return api.UpdateProject404Response{}, nil
	} else if err != nil {
		return nil, err
	}

	if request.Body.Name != nil {
		project.Name = *request.Body.Name
	}

	if request.Body.Color != nil {
		project.Color = *request.Body.Color
	}

	if request.Body.TimeBudgetHours != nil {
		budget, err := utils.FloatHoursToDuration(request.Body.TimeBudgetHours)
		if err != nil {
			return api.UpdateProject400Response{}, nil
		}
		project.TimeBudget = budget
	}

	if request.Body.TagIds != nil {
		project.TagIds = *request.Body.TagIds
	}

	if request.Body.Archived != nil {
		project.Archived = *request.Body.Archived
	}

	if request.Body.FlexEnabled != nil {
		project.FlexEnabled = *request.Body.FlexEnabled
	}

	reply, err := p.svc.UpdateProject(ctx, project)

	if errors.Is(err, model.ErrInvalidArgument) || errors.Is(err, model.ErrInvalidReference) {
		return api.UpdateProject400Response{}, nil
	} else if err != nil {
		return nil, err
	}

	return api.UpdateProject200JSONResponse(projectToAPI(reply)), nil
}

// GetProjectStats implements [api.ProjectHandler].
func (p *ProjectHandler) GetProjectStats(ctx context.Context, request api.GetProjectStatsRequestObject) (api.GetProjectStatsResponseObject, error) {
	input := mapGetProjectStatsRequestToServiceInput(request, time.Now().UTC())

	reply, err := p.svc.GetProjectStats(ctx, input)

	if errors.Is(err, model.ErrInvalidArgument) {
		return api.GetProjectStats400Response{}, nil
	} else if errors.Is(err, model.ErrUnprocessable) {
		return api.GetProjectStats422Response{}, nil
	} else if errors.Is(err, model.ErrNotFound) {
		return api.GetProjectStats404Response{}, nil
	} else if err != nil {
		return nil, errInternalServer
	}

	return mapProjectStatsToAPIResponse(reply), nil
}

func mapGetProjectStatsRequestToServiceInput(request api.GetProjectStatsRequestObject, now time.Time) service.GetProjectStatsInput {
	var intervalRaw *string
	if request.Params.Interval != nil {
		value := string(*request.Params.Interval)
		intervalRaw = &value
	}

	var granularityRaw *string
	if request.Params.Granularity != nil {
		value := string(*request.Params.Granularity)
		granularityRaw = &value
	}

	var timezoneRaw *string
	if request.Params.Timezone != nil {
		value := string(*request.Params.Timezone)
		timezoneRaw = &value
	}

	return service.GetProjectStatsInput{
		ProjectID:      request.ProjectId,
		Metric:         model.StatsMetric(request.Params.Metric),
		IntervalRaw:    intervalRaw,
		GranularityRaw: granularityRaw,
		TimezoneRaw:    timezoneRaw,
		Now:            now,
	}
}

func mapProjectStatsToAPIResponse(stats model.ProjectStats) api.GetProjectStatsResponseObject {
	series := make([]api.SeriesPoint, 0, len(stats.Series))
	for _, point := range stats.Series {
		series = append(series, api.SeriesPoint{
			Interval: formatInterval(point.Bucket),
			Value:    float32(point.Value),
		})
	}

	return api.GetProjectStats200JSONResponse(api.ProjectStats{
		ProjectId:   stats.ProjectID,
		Metric:      api.StatsMetric(stats.Metric),
		Interval:    formatInterval(stats.Interval),
		Granularity: stats.Granularity,
		Unit:        stats.Unit,
		Series:      series,
	})
}

// projectToAPI converts a project, leaving out its time totals, which only
// GetProject can include.
func projectToAPI(project model.Project) api.Project {
	apiProject := api.Project{
		Id:              project.Id,
		TagId:           project.TagId,
		Name:            project.Name,
		Color:           project.Color,
		TimeBudgetHours: utils.DurationToFloatHours(project.TimeBudget),
		Archived:        project.Archived,
		ArchivedAt:      project.ArchivedAt,
		FlexEnabled:     project.FlexEnabled,
	}
	if project.Flex != nil {
		apiProject.FlexDepositTagId = &project.Flex.DepositTagId
		apiProject.FlexWithdrawalTagId = &project.Flex.WithdrawalTagId
	}
	if len(project.TagIds) > 0 {
		apiProject.TagIds = &project.TagIds
	}
	return apiProject
}

func formatInterval(interval model.BucketRange) string {
	return fmt.Sprintf("%s/%s", interval.Start.UTC().Format(time.RFC3339), interval.End.UTC().Format(time.RFC3339))
}
