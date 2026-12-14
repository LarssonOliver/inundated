package memory

import (
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/larssonoliver/inundated/internal/model"
	"github.com/larssonoliver/inundated/internal/repository"
)

type MemoryStore struct {
	mu       sync.RWMutex
	users    []model.User
	subToId  map[string]uuid.UUID // mapping from sub to user ID for efficient lookups
	projects []model.Project
	// flexDisabledAt holds when each project with flex disabled had it
	// disabled, which archives its flex tags.
	flexDisabledAt map[uuid.UUID]time.Time
	tags           []model.Tag
	timespans      []model.Timespan
	tasks          []model.Task
	settings       []model.Settings
	sessions       []storedSession
	appPasswords   []storedAppPassword
	loginStates    []model.LoginState
}

var _ repository.Repository = (*MemoryStore)(nil)
var _ repository.SessionRepository = (*MemoryStore)(nil)
var _ repository.LoginStateRepository = (*MemoryStore)(nil)

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		mu:             sync.RWMutex{},
		users:          []model.User{},
		subToId:        make(map[string]uuid.UUID),
		projects:       []model.Project{},
		flexDisabledAt: map[uuid.UUID]time.Time{},
		tags:           []model.Tag{},
		timespans:      []model.Timespan{},
		tasks:          []model.Task{},
		settings:       []model.Settings{},
		sessions:       []storedSession{},
		appPasswords:   []storedAppPassword{},
		loginStates:    []model.LoginState{},
	}
}
