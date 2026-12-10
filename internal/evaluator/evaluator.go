package evaluator

import (
	"context"
	"log"
	"time"

	"github.com/google/uuid"

	"github.com/kuohu233/alert-system/internal/model"
)

// 下面三个接口都由"使用方"定义，只声明自己需要的方法
type RuleLister interface {
	ListRules() ([]model.AlertRule, error)
}

type MetricSource interface {
	Fetch(clusterID, metricType string) (float64, error)
}

type Deduplicator interface {
	TryAcquire(ctx context.Context, key string, ttl time.Duration) (bool, error)
	Release(ctx context.Context, key string) error
}

type Publisher interface {
	SendAlert(ctx context.Context, event *model.AlertEvent) error
}

type Evaluator struct {
	rules       RuleLister
	metrics     MetricSource
	dedup       Deduplicator
	publisher   Publisher
	interval    time.Duration
	dedupTTL    time.Duration
	breachStart map[string]time.Time // ruleID -> 开始持续超阈值的时间
	firing      map[string]bool      // ruleID -> 是否已发出 firing
}

func New(rules RuleLister, metrics MetricSource, dedup Deduplicator,
	publisher Publisher, interval, dedupTTL time.Duration) *Evaluator {
	return &Evaluator{
		rules: rules, metrics: metrics, dedup: dedup, publisher: publisher,
		interval: interval, dedupTTL: dedupTTL,
		breachStart: make(map[string]time.Time),
		firing:      make(map[string]bool),
	}
}

func (e *Evaluator) Run(ctx context.Context) {
	ticker := time.NewTicker(e.interval)
	defer ticker.Stop()

	log.Printf("evaluator started, interval=%s", e.interval)
	for {
		select {
		case <-ctx.Done():
			log.Println("evaluator stopped")
			return
		case <-ticker.C:
			e.evaluate(ctx)
		}
	}
}

func (e *Evaluator) evaluate(ctx context.Context) {
	rules, err := e.rules.ListRules()
	if err != nil {
		log.Printf("evaluator: list rules failed: %v", err)
		return
	}

	for _, rule := range rules {
		if !rule.Enabled {
			continue
		}

		value, err := e.metrics.Fetch(rule.ClusterID, rule.MetricType)
		if err != nil {
			log.Printf("evaluator: fetch metric for rule %s failed: %v", rule.ID, err)
			continue
		}

		if value <= rule.Threshold {
			delete(e.breachStart, rule.ID) // 恢复正常，重置持续时间
			if e.firing[rule.ID] {
				e.resolve(ctx, rule, value)
			}
			continue
		}

		start, ok := e.breachStart[rule.ID]
		if !ok {
			start = time.Now()
			e.breachStart[rule.ID] = start
		}
		if time.Since(start) < time.Duration(rule.Duration)*time.Second {
			continue // 超阈值但还没持续够久
		}

		e.fire(ctx, rule, value)
	}
}

func (e *Evaluator) fire(ctx context.Context, rule model.AlertRule, value float64) {
	ok, err := e.dedup.TryAcquire(ctx, "alert:sent:"+rule.ID, e.dedupTTL)
	if err != nil {
		log.Printf("evaluator: dedup failed for rule %s: %v", rule.ID, err)
		return
	}
	if !ok {
		return // ttl 内已经发过，跳过
	}

	event := &model.AlertEvent{
		ID:          uuid.NewString(),
		RuleID:      rule.ID,
		ClusterID:   rule.ClusterID,
		MetricType:  rule.MetricType,
		MetricValue: value,
		Threshold:   rule.Threshold,
		Status:      "firing",
		FiredAt:     time.Now(),
	}
	if err := e.publisher.SendAlert(ctx, event); err != nil {
		log.Printf("evaluator: send alert failed for rule %s: %v", rule.ID, err)
		return
	}
	e.firing[rule.ID] = true
	log.Printf("alert fired: rule=%s cluster=%s value=%.2f threshold=%.2f",
		rule.ID, rule.ClusterID, value, rule.Threshold)
}

func (e *Evaluator) resolve(ctx context.Context, rule model.AlertRule, value float64) {
	now := time.Now()
	event := &model.AlertEvent{
		ID:          uuid.NewString(),
		RuleID:      rule.ID,
		ClusterID:   rule.ClusterID,
		MetricType:  rule.MetricType,
		MetricValue: value,
		Threshold:   rule.Threshold,
		Status:      "resolved",
		FiredAt:     now,
		ResolvedAt:  &now,
	}
	if err := e.publisher.SendAlert(ctx, event); err != nil {
		log.Printf("evaluator: send resolved failed for rule %s: %v", rule.ID, err)
		return // 保留 firing 状态，下一轮重试
	}
	delete(e.firing, rule.ID)
	if err := e.dedup.Release(ctx, "alert:sent:"+rule.ID); err != nil {
		log.Printf("evaluator: release dedup failed for rule %s: %v", rule.ID, err)
	}
	log.Printf("alert resolved: rule=%s cluster=%s value=%.2f", rule.ID, rule.ClusterID, value)
}
