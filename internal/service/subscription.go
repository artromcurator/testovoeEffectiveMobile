package service

import (
	"context"
	"fmt"
	"time"

	"github.com/forIinRanger/subscriptions-service/internal/model"
	"github.com/forIinRanger/subscriptions-service/internal/repository"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type SubscriptionService struct {
	repo   *repository.SubscriptionRepository
	logger *zap.Logger
}

func New(repo *repository.SubscriptionRepository, logger *zap.Logger) *SubscriptionService {
	return &SubscriptionService{repo: repo, logger: logger}
}

func (s *SubscriptionService) Create(ctx context.Context, req *model.CreateSubscriptionRequest) (*model.Subscription, error) {
	userID, err := uuid.Parse(req.UserID)
	if err != nil {
		return nil, fmt.Errorf("invalid user_id: %w", err)
	}

	startDate, err := parseMonthYear(req.StartDate)
	if err != nil {
		return nil, err
	}

	sub := &model.Subscription{
		ID:          uuid.New(),
		ServiceName: req.ServiceName,
		Price:       req.Price,
		UserID:      userID,
		StartDate:   startDate,
		CreatedAt:   time.Now().UTC(),
		UpdatedAt:   time.Now().UTC(),
	}

	if req.EndDate != nil {
		endDate, err := parseMonthYear(*req.EndDate)
		if err != nil {
			return nil, err
		}
		if !endDate.After(startDate) {
			return nil, fmt.Errorf("Дата конца должна быть после даты начала")
		}
		sub.EndDate = &endDate
	}

	created, err := s.repo.Create(ctx, sub)
	if err != nil {
		s.logger.Error("не получилось создать подписку", zap.Error(err))
		return nil, fmt.Errorf("create subscription: %w", err)
	}

	s.logger.Info("Подписка создана.",
		zap.String("id", created.ID.String()),
		zap.String("user_id", created.UserID.String()),
		zap.String("service", created.ServiceName),
	)
	return created, nil
}

func (s *SubscriptionService) GetByID(ctx context.Context, id uuid.UUID) (*model.Subscription, error) {
	sub, err := s.repo.GetByID(ctx, id)
	if err != nil {
		s.logger.Warn("Подписка не найдена.", zap.String("id", id.String()))
		return nil, err
	}
	return sub, nil
}

func (s *SubscriptionService) List(ctx context.Context, userIDStr *string, serviceName *string) ([]*model.Subscription, error) {
	var userID *uuid.UUID
	if userIDStr != nil {
		id, err := uuid.Parse(*userIDStr)
		if err != nil {
			return nil, fmt.Errorf("неверный user id: %w", err)
		}
		userID = &id
	}

	subs, err := s.repo.List(ctx, userID, serviceName)
	if err != nil {
		s.logger.Error("не удалось отобразить лист с подписками", zap.Error(err))
		return nil, fmt.Errorf("лист с подписками: %w", err)
	}

	s.logger.Info("подписок найдено:", zap.Int("count", len(subs)))
	return subs, nil
}

func (s *SubscriptionService) Update(ctx context.Context, id uuid.UUID, req *model.UpdateSubscriptionRequest) (*model.Subscription, error) {
	updated, err := s.repo.Update(ctx, id, req)
	if err != nil {
		s.logger.Error("не удалось обновить подписку",
			zap.String("id", id.String()), zap.Error(err))
		return nil, err
	}

	s.logger.Info("подписка обновлена", zap.String("id", id.String()))
	return updated, nil
}

func (s *SubscriptionService) Delete(ctx context.Context, id uuid.UUID) error {
	if err := s.repo.Delete(ctx, id); err != nil {
		s.logger.Error("не удалось удалить подписку",
			zap.String("id", id.String()), zap.Error(err))
		return err
	}

	s.logger.Info("подписка удалеан", zap.String("id", id.String()))
	return nil
}

func (s *SubscriptionService) TotalCost(ctx context.Context, req *model.TotalCostRequest) (*model.TotalCostResponse, error) {
	from, err := parseMonthYear(req.From)
	if err != nil {
		return nil, fmt.Errorf("неверная начальная дата: %w", err)
	}
	to, err := parseMonthYear(req.To)
	if err != nil {
		return nil, fmt.Errorf("неверная конечная дата: %w", err)
	}
	if to.Before(from) {
		return nil, fmt.Errorf("'to' must not be before 'from'")
	}

	var userID *uuid.UUID
	if req.UserID != nil {
		id, err := uuid.Parse(*req.UserID)
		if err != nil {
			return nil, fmt.Errorf("invalid user_id: %w", err)
		}
		userID = &id
	}

	total, err := s.repo.TotalCost(ctx, from, to, userID, req.ServiceName)
	if err != nil {
		s.logger.Error("failed to calculate total cost", zap.Error(err))
		return nil, fmt.Errorf("total cost: %w", err)
	}

	s.logger.Info("total cost calculated",
		zap.Int("total", total),
		zap.String("from", req.From),
		zap.String("to", req.To),
	)

	return &model.TotalCostResponse{
		TotalCost: total,
		From:      req.From,
		To:        req.To,
	}, nil
}

func parseMonthYear(s string) (time.Time, error) {
	t, err := time.Parse("01-2006", s)
	if err != nil {
		return time.Time{}, fmt.Errorf("неверный формат даты %q, нужно ММ-ГГГГ", s)
	}
	return t, nil
}
