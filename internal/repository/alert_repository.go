package repository

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/kuohu233/alert-system/internal/model"
)

// AlertRepository 定义接口
// 接口的好处：将来测试时可以用假数据替换真实数据库
type AlertRepository interface {
	CreateRule(rule *model.AlertRule) error
	FindRuleByID(id string) (*model.AlertRule, error)
	ListRules() ([]model.AlertRule, error)
	UpdateRule(rule *model.AlertRule) error
	DeleteRule(id string) error

	CreateEvent(event *model.AlertEvent) error
	ResolveEvent(ruleID string, resolvedAt time.Time) error // ← 新增
	//	ListEvents() ([]model.AlertEvent, error)
	ListEvents(q model.EventQuery) ([]model.AlertEvent, error) // offset
}

// postgresAlertRepository 是真正的实现
type postgresAlertRepository struct {
	db *sql.DB
}

var ErrNotFound = errors.New("record not found")

// NewAlertRepository 创建一个新的 repository
// 返回接口类型而不是具体类型，调用方只知道接口，不知道内部实现
func NewAlertRepository(db *sql.DB) AlertRepository {
	return &postgresAlertRepository{db: db}
}

func (r *postgresAlertRepository) CreateRule(rule *model.AlertRule) error {
	query := `
		INSERT INTO alert_rules (id, name, cluster_id, metric_type, threshold, duration, enabled)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING created_at, updated_at`

	err := r.db.QueryRow(
		query,
		rule.ID, rule.Name, rule.ClusterID, rule.MetricType,
		rule.Threshold, rule.Duration, rule.Enabled,
	).Scan(&rule.CreatedAt, &rule.UpdatedAt)
	if err != nil {
		return fmt.Errorf("failed to create alert rule: %w", err)
	}
	return nil
}

func (r *postgresAlertRepository) FindRuleByID(id string) (*model.AlertRule, error) {
	query := `
		SELECT id, name, cluster_id, metric_type, threshold, duration, enabled, created_at, updated_at
		FROM alert_rules
		WHERE id = $1`

	var rule model.AlertRule
	err := r.db.QueryRow(query, id).Scan(
		&rule.ID, &rule.Name, &rule.ClusterID, &rule.MetricType,
		&rule.Threshold, &rule.Duration, &rule.Enabled,
		&rule.CreatedAt, &rule.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to find alert rule: %w", err)
	}
	return &rule, nil
}

func (r *postgresAlertRepository) ListRules() ([]model.AlertRule, error) {
	query := `
		SELECT id, name, cluster_id, metric_type, threshold, duration, enabled, created_at, updated_at
		FROM alert_rules
		ORDER BY created_at DESC`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to list alert rules: %w", err)
	}
	defer rows.Close()

	rules := []model.AlertRule{}
	for rows.Next() {
		var rule model.AlertRule
		if err := rows.Scan(
			&rule.ID, &rule.Name, &rule.ClusterID, &rule.MetricType,
			&rule.Threshold, &rule.Duration, &rule.Enabled,
			&rule.CreatedAt, &rule.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("failed to scan alert rule: %w", err)
		}
		rules = append(rules, rule)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate alert rules: %w", err)
	}
	return rules, nil
}

func (r *postgresAlertRepository) UpdateRule(rule *model.AlertRule) error {
	query := `
		UPDATE alert_rules
		SET name = $1, cluster_id = $2, metric_type = $3,
		    threshold = $4, duration = $5, enabled = $6,
		    updated_at = NOW()
		WHERE id = $7
		RETURNING updated_at`

	err := r.db.QueryRow(
		query,
		rule.Name, rule.ClusterID, rule.MetricType,
		rule.Threshold, rule.Duration, rule.Enabled,
		rule.ID,
	).Scan(&rule.UpdatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
		return fmt.Errorf("failed to update alert rule: %w", err)
	}
	return nil
}

func (r *postgresAlertRepository) DeleteRule(id string) error {
	result, err := r.db.Exec(`DELETE FROM alert_rules WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("failed to delete alert rule: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

//func (r *postgresAlertRepository) CreateEvent(event *model.AlertEvent) error {
//	query := `
//		INSERT INTO alert_events (id, rule_id, cluster_id, metric_type, metric_value, threshold, status)
//		VALUES ($1, $2, $3, $4, $5, $6, $7)
//		RETURNING fired_at`
//
//	err := r.db.QueryRow(
//		query, event.ID, event.RuleID, event.ClusterID, event.MetricType, event.MetricValue, event.Threshold, event.Status).Scan(&event.FiredAt)
//	if err != nil {
//		return fmt.Errorf("failed to create alert event: %w", err)
//	}
//	return nil
//}

func (r *postgresAlertRepository) CreateEvent(event *model.AlertEvent) error {
	// IsZero() 判断是否是 0001-01-01 零值
	if event.FiredAt.IsZero() {
		event.FiredAt = time.Now()
	}

	query := `
		INSERT INTO alert_events (id, rule_id, cluster_id, metric_type, metric_value, threshold, status)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (id) DO NOTHING`

	_, err := r.db.Exec(
		query,
		event.ID, event.RuleID, event.ClusterID, event.MetricType,
		event.MetricValue, event.Threshold, event.Status,
	)
	if err != nil {
		return fmt.Errorf("failed to create alert event: %w", err)
	}
	return nil
}

func (r *postgresAlertRepository) ResolveEvent(ruleID string, resolvedAt time.Time) error {
	_, err := r.db.Exec(`
		UPDATE alert_events
		SET status = 'resolved', resolved_at = $2
		WHERE rule_id = $1 AND status = 'firing'`, ruleID, resolvedAt)
	if err != nil {
		return fmt.Errorf("failed to resolve alert event: %w", err)
	}
	return nil
}

func (r *postgresAlertRepository) ListEvents(q model.EventQuery) ([]model.AlertEvent, error) {
	query := `
		SELECT id, rule_id, cluster_id, metric_type, metric_value, threshold, status, fired_at, resolved_at
		FROM alert_events
		WHERE ($1 = '' OR rule_id = $1)
		  AND ($2 = '' OR cluster_id = $2)
		ORDER BY fired_at DESC
		LIMIT $3 OFFSET $4`

	rows, err := r.db.Query(query, q.RuleID, q.ClusterID, q.Limit, q.Offset)
	if err != nil {
		return nil, fmt.Errorf("failed to list alert events: %w", err)
	}
	defer rows.Close()

	events := []model.AlertEvent{}
	for rows.Next() {
		var event model.AlertEvent
		if err := rows.Scan(
			&event.ID, &event.RuleID, &event.ClusterID, &event.MetricType, &event.MetricValue,
			&event.Threshold, &event.Status, &event.FiredAt, &event.ResolvedAt,
		); err != nil {
			return nil, fmt.Errorf("failed to scan alert event: %w", err)
		}
		events = append(events, event)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate alert events: %w", err)
	}
	return events, nil
}
