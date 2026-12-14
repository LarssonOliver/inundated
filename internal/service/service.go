package service

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/larssonoliver/inundated/internal/model"
	"github.com/larssonoliver/inundated/internal/repository"
)

type ServiceImpl struct {
	repository           repository.Repository
	registrationDisabled bool
}

var _ Service = (*ServiceImpl)(nil)

// ServiceOption tweaks a ServiceImpl at construction time.
type ServiceOption func(*ServiceImpl)

func WithRegistrationDisabled(disabled bool) ServiceOption {
	return func(s *ServiceImpl) { s.registrationDisabled = disabled }
}

func NewService(repository repository.Repository, opts ...ServiceOption) *ServiceImpl {
	s := &ServiceImpl{
		repository: repository,
	}
	for _, o := range opts {
		o(s)
	}
	return s
}

type Service interface {
	UserService
	TagService
	ProjectService
	TimespanService
	TaskService
	SettingsService
	AppPasswordService
	CalendarService
}

type UserService interface {
	GetCurrentUser(ctx context.Context) (model.User, error)
	GetUserBySub(ctx context.Context, sub string) (model.User, error)
	GetOrCreateUserByIdentity(ctx context.Context, identity model.UserIdentity) (model.User, error)
}

type TagServiceGetIncludes struct {
	TotalTime bool
}

type TagService interface {
	GetTag(ctx context.Context, id uuid.UUID, includes *TagServiceGetIncludes) (model.Tag, error)
	ListTags(ctx context.Context, params model.TagListParams) (model.Page[model.Tag], error)
	CreateTag(ctx context.Context, tag model.Tag) (model.Tag, error)
	UpdateTag(ctx context.Context, tag model.Tag) (model.Tag, error)
	DeleteTag(ctx context.Context, id uuid.UUID) error
	GetTagStats(ctx context.Context, input GetTagStatsInput) (model.TagStats, error)
}

type GetTagStatsInput struct {
	TagID          uuid.UUID
	Metric         model.StatsMetric
	IntervalRaw    *string
	GranularityRaw *string
	TimezoneRaw    *string
	Now            time.Time
}

type ProjectServiceGetIncludes struct {
	TotalTime bool
	// TaskTime fills in Project.TaskTime.
	TaskTime bool
	// FlexBalance fills in Project.Flex.Balance.
	FlexBalance bool
}

type ProjectService interface {
	GetProject(ctx context.Context, id uuid.UUID, includes *ProjectServiceGetIncludes) (model.Project, error)
	ListProjects(ctx context.Context, params model.PaginationParams) (model.Page[model.Project], error)
	CreateProject(ctx context.Context, project model.Project) (model.Project, error)
	UpdateProject(ctx context.Context, project model.Project) (model.Project, error)
	DeleteProject(ctx context.Context, id uuid.UUID) error
	GetProjectStats(ctx context.Context, input GetProjectStatsInput) (model.ProjectStats, error)
}

type GetProjectStatsInput struct {
	ProjectID      uuid.UUID
	Metric         model.StatsMetric
	IntervalRaw    *string
	GranularityRaw *string
	TimezoneRaw    *string
	Now            time.Time
}

type TimespanService interface {
	GetTimespan(ctx context.Context, id uuid.UUID) (model.Timespan, error)
	ListTimespans(ctx context.Context, params model.PaginationParams, intervalRaw *string) (model.Page[model.Timespan], error)
	CreateTimespan(ctx context.Context, timespan model.Timespan) (model.Timespan, error)
	UpdateTimespan(ctx context.Context, timespan model.Timespan) (model.Timespan, error)
	DeleteTimespan(ctx context.Context, id uuid.UUID) error
}

// TaskServiceIncludes selects the computed fields GetTask and ListTasks fill
// in: Task.TotalTime and Task.ProjectIds.
type TaskServiceIncludes struct {
	TotalTime  bool
	ProjectIds bool
}

// TaskService manages tasks. Each task owns a task tag, created and deleted
// with it; see [repository.TaskRepository] for how closing, moving and
// deleting ripple through a task's subtasks.
type TaskService interface {
	GetTask(ctx context.Context, id uuid.UUID, includes *TaskServiceIncludes) (model.Task, error)
	ListTasks(ctx context.Context, params model.TaskListParams, includes *TaskServiceIncludes) (model.Page[model.Task], error)
	CreateTask(ctx context.Context, task model.Task) (model.Task, error)
	UpdateTask(ctx context.Context, id uuid.UUID, patch model.TaskPatch) (model.Task, error)
	MoveTask(ctx context.Context, id uuid.UUID, parentId *uuid.UUID, afterId *uuid.UUID) (model.Task, error)
	DeleteTask(ctx context.Context, id uuid.UUID) error
}

// SettingsService manages the current scope's settings singleton. GetSettings
// lazily creates a default row the first time a scope is asked for it, so it
// never returns model.ErrNotFound; UpdateSettings expects the caller to have
// fetched the current settings first and merged in only the fields it means
// to change (the same wholesale-replace contract as UpdateTag/UpdateProject).
type SettingsService interface {
	GetSettings(ctx context.Context) (model.Settings, error)
	UpdateSettings(ctx context.Context, settings model.Settings) (model.Settings, error)
}

type AppPasswordService interface {
	ListAppPasswords(ctx context.Context) ([]model.AppPassword, error)
	// CreateAppPassword returns the stored password and its plaintext token.
	CreateAppPassword(ctx context.Context, name string) (model.AppPassword, string, error)
	DeleteAppPassword(ctx context.Context, id uuid.UUID) error
	// AuthenticateAppPassword is unscoped and records use (throttled).
	AuthenticateAppPassword(ctx context.Context, token string) (model.AppPassword, error)
}

// CalendarService lists what the CalDAV endpoint serves, reading every page.
type CalendarService interface {
	// ListCalendarTimespans returns every timespan in scope overlapping [from, to); nil bounds are open.
	ListCalendarTimespans(ctx context.Context, from, to *time.Time) ([]model.Timespan, error)
	// ListCalendarTasks returns open tasks and those closed at or after closedSince.
	ListCalendarTasks(ctx context.Context, closedSince time.Time) ([]model.Task, error)
	// ListCalendarTags returns every tag in scope, owned and archived ones included.
	ListCalendarTags(ctx context.Context) (map[uuid.UUID]model.Tag, error)
	// GetCalendarTimespan finds the timespan a CalDAV client created under name.
	GetCalendarTimespan(ctx context.Context, name string) (model.Timespan, error)
	// GetCalendarTask finds the task a CalDAV client created under name.
	GetCalendarTask(ctx context.Context, name string) (model.Task, error)
}
