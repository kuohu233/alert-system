package evaluator

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/kuohu233/alert-system/internal/model"
)

type fakeRules struct{ rules []model.AlertRule }

func (f *fakeRules) ListRules() ([]model.AlertRule, error) { return f.rules, nil }

type fakeMetrics struct{ value float64 }

func (f *fakeMetrics) Fetch(clusterID, metricType string) (float64, error) {
	return f.value, nil
}

// 第一次返回 true，之后返回 false，模拟 SetNX
type fakeDedup struct {
	mu   sync.Mutex
	seen map[string]bool
}

func newFakeDedup() *fakeDedup { return &fakeDedup{seen: map[string]bool{}} }

func (f *fakeDedup) TryAcquire(ctx context.Context, key string, ttl time.Duration) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.seen[key] {
		return false, nil
	}
	f.seen[key] = true
	return true, nil
}

func (f *fakeDedup) Release(ctx context.Context, key string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.seen, key)
	return nil
}

type fakePublisher struct {
	mu     sync.Mutex
	events []*model.AlertEvent
}

func (f *fakePublisher) SendAlert(ctx context.Context, e *model.AlertEvent) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.events = append(f.events, e)
	return nil
}

func (f *fakePublisher) count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.events)
}

func newEvaluator(rules []model.AlertRule, value float64) (*Evaluator, *fakePublisher) {
	pub := &fakePublisher{}
	ev := New(&fakeRules{rules}, &fakeMetrics{value}, newFakeDedup(), pub,
		time.Second, time.Minute)
	return ev, pub
}

func rule(duration int) model.AlertRule {
	return model.AlertRule{
		ID: "r1", ClusterID: "c1", MetricType: "cpu_usage",
		Threshold: 80, Duration: duration, Enabled: true,
	}
}

func TestFiresWhenAboveThreshold(t *testing.T) {
	ev, pub := newEvaluator([]model.AlertRule{rule(0)}, 95)

	ev.evaluate(context.Background())

	if pub.count() != 1 {
		t.Fatalf("published %d events, want 1", pub.count())
	}
	e := pub.events[0]
	if e.RuleID != "r1" || e.Status != "firing" || e.MetricValue != 95 {
		t.Errorf("unexpected event: %+v", e)
	}
}

func TestNoAlertBelowThreshold(t *testing.T) {
	ev, pub := newEvaluator([]model.AlertRule{rule(0)}, 50)

	ev.evaluate(context.Background())

	if pub.count() != 0 {
		t.Errorf("published %d events, want 0", pub.count())
	}
}

func TestDisabledRuleIsSkipped(t *testing.T) {
	r := rule(0)
	r.Enabled = false
	ev, pub := newEvaluator([]model.AlertRule{r}, 95)

	ev.evaluate(context.Background())

	if pub.count() != 0 {
		t.Errorf("published %d events for disabled rule, want 0", pub.count())
	}
}

func TestDedupSuppressesRepeatedAlerts(t *testing.T) {
	ev, pub := newEvaluator([]model.AlertRule{rule(0)}, 95)

	for i := 0; i < 5; i++ {
		ev.evaluate(context.Background())
	}

	if pub.count() != 1 {
		t.Errorf("published %d events across 5 evaluations, want 1", pub.count())
	}
}

func TestDurationNotReachedDoesNotFire(t *testing.T) {
	ev, pub := newEvaluator([]model.AlertRule{rule(3600)}, 95) // 需持续 1 小时

	ev.evaluate(context.Background())
	ev.evaluate(context.Background())

	if pub.count() != 0 {
		t.Errorf("published %d events before duration elapsed, want 0", pub.count())
	}
}

func TestDurationReachedFires(t *testing.T) {
	ev, pub := newEvaluator([]model.AlertRule{rule(60)}, 95)

	// 模拟"60 秒前就开始超阈值"，避免测试里真的 sleep
	ev.breachStart["r1"] = time.Now().Add(-61 * time.Second)
	ev.evaluate(context.Background())

	if pub.count() != 1 {
		t.Errorf("published %d events after duration elapsed, want 1", pub.count())
	}
}

func TestRecoveryResetsBreachTimer(t *testing.T) {
	r := rule(60)
	metrics := &fakeMetrics{value: 95}
	pub := &fakePublisher{}
	ev := New(&fakeRules{[]model.AlertRule{r}}, metrics, newFakeDedup(), pub,
		time.Second, time.Minute)

	ev.evaluate(context.Background()) // 开始计时
	if _, ok := ev.breachStart["r1"]; !ok {
		t.Fatal("expected breach timer to start")
	}

	metrics.value = 10 // 恢复正常
	ev.evaluate(context.Background())
	if _, ok := ev.breachStart["r1"]; ok {
		t.Error("expected breach timer to reset after recovery")
	}
}

func TestResolvedPublishedOnRecovery(t *testing.T) {
	metrics := &fakeMetrics{value: 95}
	pub := &fakePublisher{}
	ev := New(&fakeRules{[]model.AlertRule{rule(0)}}, metrics, newFakeDedup(), pub,
		time.Second, time.Minute)

	ev.evaluate(context.Background()) // firing
	metrics.value = 10
	ev.evaluate(context.Background()) // 恢复

	if pub.count() != 2 {
		t.Fatalf("published %d events, want 2", pub.count())
	}
	last := pub.events[1]
	if last.Status != "resolved" || last.ResolvedAt == nil {
		t.Errorf("unexpected resolved event: %+v", last)
	}
}

func TestNoResolvedWithoutFiring(t *testing.T) {
	ev, pub := newEvaluator([]model.AlertRule{rule(0)}, 10)
	ev.evaluate(context.Background())
	ev.evaluate(context.Background())
	if pub.count() != 0 {
		t.Errorf("published %d events, want 0", pub.count())
	}
}

func TestNoResolvedWhileStillPending(t *testing.T) {
	metrics := &fakeMetrics{value: 95}
	pub := &fakePublisher{}
	ev := New(&fakeRules{[]model.AlertRule{rule(3600)}}, metrics, newFakeDedup(), pub,
		time.Second, time.Minute)

	ev.evaluate(context.Background()) // pending
	metrics.value = 10
	ev.evaluate(context.Background())

	if pub.count() != 0 {
		t.Errorf("published %d events, want 0", pub.count())
	}
}

func TestRefireAfterResolve(t *testing.T) {
	metrics := &fakeMetrics{value: 95}
	pub := &fakePublisher{}
	ev := New(&fakeRules{[]model.AlertRule{rule(0)}}, metrics, newFakeDedup(), pub,
		time.Second, time.Minute)

	ev.evaluate(context.Background()) // firing
	metrics.value = 10
	ev.evaluate(context.Background()) // resolved
	metrics.value = 95
	ev.evaluate(context.Background()) // 再次 firing

	if pub.count() != 3 {
		t.Errorf("published %d events, want 3", pub.count())
	}
}
