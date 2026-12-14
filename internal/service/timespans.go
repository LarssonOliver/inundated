package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/larssonoliver/inundated/internal/model"
	"github.com/larssonoliver/inundated/internal/utils"
)

func (s *ServiceImpl) GetTimespan(ctx context.Context, id uuid.UUID) (model.Timespan, error) {
	scope, err := ownerScope(ctx)
	if err != nil {
		return model.Timespan{}, err
	}
	return s.repository.GetTimespan(ctx, scope, id)
}

func (s *ServiceImpl) ListTimespans(ctx context.Context, params model.PaginationParams, intervalRaw *string) (model.Page[model.Timespan], error) {
	scope, err := ownerScope(ctx)
	if err != nil {
		return model.Page[model.Timespan]{}, err
	}

	listParams := model.TimespanListParams{PaginationParams: params}

	interval := ""
	if intervalRaw != nil {
		interval = strings.TrimSpace(*intervalRaw)
	}
	if interval != "" {
		resolved, err := utils.ParseISO8601Interval(interval, time.Now().UTC(), time.UTC)
		if err != nil {
			if errors.Is(err, utils.ErrISO8601Unprocessable) {
				return model.Page[model.Timespan]{}, model.ErrUnprocessable
			}
			return model.Page[model.Timespan]{}, model.ErrInvalidArgument
		}
		listParams.From = &resolved.Start
		listParams.To = &resolved.End
	}

	return s.repository.ListTimespans(ctx, scope, listParams)
}

func (s *ServiceImpl) CreateTimespan(ctx context.Context, timespan model.Timespan) (model.Timespan, error) {
	scope, err := ownerScope(ctx)
	if err != nil {
		return model.Timespan{}, err
	}
	if err := s.rejectBothFlexTags(ctx, scope, timespan.TagIds); err != nil {
		return model.Timespan{}, err
	}
	timespan.Id = uuid.New()
	return s.repository.CreateTimespan(ctx, scope, timespan)
}

func (s *ServiceImpl) UpdateTimespan(ctx context.Context, timespan model.Timespan) (model.Timespan, error) {
	scope, err := ownerScope(ctx)
	if err != nil {
		return model.Timespan{}, err
	}
	if err := s.rejectBothFlexTags(ctx, scope, timespan.TagIds); err != nil {
		return model.Timespan{}, err
	}
	return s.repository.UpdateTimespan(ctx, scope, timespan)
}

// rejectBothFlexTags returns model.ErrInvalidArgument if tagIds holds both
// the deposit and the withdrawal tag of one project.
func (s *ServiceImpl) rejectBothFlexTags(ctx context.Context, scope model.OwnerScope, tagIds []uuid.UUID) error {
	if len(tagIds) < 2 {
		return nil
	}
	params := model.TagListParams{
		PaginationParams: model.PaginationParams{Limit: len(tagIds), IncludeArchived: true},
		Kinds:            []model.TagKind{model.TagKind(model.TagOwnerProjectFlexDeposit), model.TagKind(model.TagOwnerProjectFlexWithdrawal)},
		Ids:              tagIds,
	}
	page, err := s.repository.ListTags(ctx, scope, params)
	if err != nil {
		return err
	}
	deposited := map[uuid.UUID]bool{}
	for _, tag := range page.Data {
		if tag.Owner != nil && tag.Owner.Kind == model.TagOwnerProjectFlexDeposit {
			deposited[tag.Owner.Id] = true
		}
	}
	for _, tag := range page.Data {
		if tag.Owner != nil && tag.Owner.Kind == model.TagOwnerProjectFlexWithdrawal && deposited[tag.Owner.Id] {
			return fmt.Errorf("%w: a time span can't carry both flex tags of one project", model.ErrInvalidArgument)
		}
	}
	return nil
}

func (s *ServiceImpl) DeleteTimespan(ctx context.Context, id uuid.UUID) error {
	scope, err := ownerScope(ctx)
	if err != nil {
		return err
	}
	return s.repository.DeleteTimespan(ctx, scope, id)
}
