package model

import (
	"slices"
	"time"

	"github.com/google/uuid"
)

type Project struct {
	Id         uuid.UUID
	Name       string
	Color      string
	TimeBudget *time.Duration
	// TagId is the project's own project tag (see TagOwnerProject).
	// Timespans and tasks carrying it count toward the project, as do
	// those reaching any of TagIds, which never include it.
	TagId     uuid.UUID
	TagIds    []uuid.UUID
	TotalTime *time.Duration
	// TaskTime is the part of TotalTime logged on the project's tasks.
	TaskTime *time.Duration
	UserId   *uuid.UUID
	Archived bool
	// ArchivedAt is when the project was archived, set by the store while
	// Archived is. Ignored on update.
	ArchivedAt *time.Time
	// FlexEnabled is whether the project has a flex account in use: what
	// clients write and read. Flex is set once it has ever been enabled.
	FlexEnabled bool
	// Flex is set by the store once flex has ever been enabled, and stays
	// set while it is disabled. Ignored on write. Balance is only filled
	// when requested.
	Flex *ProjectFlex
}

// ProjectFlex is a project's flex account: time deposited under one owned
// tag and withdrawn under another. Balance is the deposited time less the
// withdrawn time.
type ProjectFlex struct {
	DepositTagId    uuid.UUID
	WithdrawalTagId uuid.UUID
	Balance         *time.Duration
}

// SetArchivedAt sets when the project was archived, nil if it isn't, and
// Archived with it.
func (p *Project) SetArchivedAt(at *time.Time) {
	p.Archived = at != nil
	p.ArchivedAt = at
}

// EffectiveTagIds returns every tag that counts toward the project: its
// linked TagIds, its own project tag and its flex deposit tag. The
// withdrawal tag doesn't count: it takes time out of the account instead.
func (p Project) EffectiveTagIds() []uuid.UUID {
	ids := slices.Clone(p.TagIds)
	if p.TagId != uuid.Nil {
		ids = append(ids, p.TagId)
	}
	if p.Flex != nil {
		ids = append(ids, p.Flex.DepositTagId)
	}
	return ids
}
