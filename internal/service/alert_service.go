package service

import (
	"errors"
	"fmt"

	"github.com/google/uuid"

	"github.com/kuohu233/alert-system/internal/model"
	"github.com/kuohu233/alert-system/internal/repository"
)

var (
	ErrNotFound     = errors.New("alert rule not found")
	ErrInvalidInput = errors.New("invalid input")
)

type AlertService interface {
	CreateRule(rule *model.AlertRule) error
	GetRule(id string) (*model.AlertRule, error)
	ListRules() ([]model.AlertRule, error)
	UpdateRule(rule *model.AlertRule) error
	DeleteRule(id string) error
	ListEvents(q model.EventQuery) ([]model.AlertEvent, error)
}

type alertService struct {
	repo repository.AlertRepository
}

func NewAlertService(repo repository.AlertRepository) AlertService {
	return &alertService{repo: repo}
}

var validMetricTypes = map[string]bool{
	"cpu_usage":    true,
	"disk_latency": true,
	"memory_usage": true,
}

func validateRule(rule *model.AlertRule) error {
	if rule.Name == "" {
		return fmt.Errorf("%w: name is required", ErrInvalidInput)
	}
	if rule.ClusterID == "" {
		return fmt.Errorf("%w: cluster_id is required", ErrInvalidInput)
	}
	if !validMetricTypes[rule.MetricType] {
		return fmt.Errorf("%w: unsupported metric_type %q", ErrInvalidInput, rule.MetricType)
	}
	if rule.Threshold <= 0 {
		return fmt.Errorf("%w: threshold must be positive", ErrInvalidInput)
	}
	if rule.Duration < 0 {
		return fmt.Errorf("%w: duration must not be negative", ErrInvalidInput)
	}
	return nil
}

func (s *alertService) CreateRule(rule *model.AlertRule) error {
	if err := validateRule(rule); err != nil {
		return err
	}
	rule.ID = uuid.NewString()
	return s.repo.CreateRule(rule)
}

func (s *alertService) GetRule(id string) (*model.AlertRule, error) {
	rule, err := s.repo.FindRuleByID(id)
	if err != nil {
		return nil, err
	}
	if rule == nil {
		return nil, ErrNotFound
	}
	return rule, nil
}

func (s *alertService) ListRules() ([]model.AlertRule, error) {
	return s.repo.ListRules()
}

func (s *alertService) UpdateRule(rule *model.AlertRule) error {
	if err := validateRule(rule); err != nil {
		return err
	}
	if err := s.repo.UpdateRule(rule); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return ErrNotFound
		}
		return err
	}
	return nil
}

func (s *alertService) DeleteRule(id string) error {
	if err := s.repo.DeleteRule(id); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return ErrNotFound
		}
		return err
	}
	return nil
}

//	func (s *alertService) ListEvents() ([]model.AlertEvent, error) {
//		return s.repo.ListEvents()
//	}
//
// offset
func (s *alertService) ListEvents(q model.EventQuery) ([]model.AlertEvent, error) {
	if q.Limit <= 0 {
		q.Limit = 20
	}
	if q.Limit > 100 {
		q.Limit = 100 // 防止客户端一次拉太多
	}
	if q.Offset < 0 {
		return nil, fmt.Errorf("%w: offset must not be negative", ErrInvalidInput)
	}
	return s.repo.ListEvents(q)
}
