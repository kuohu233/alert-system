package service

import (
	"errors"
	"testing"

	"github.com/kuohu233/alert-system/internal/model"
)

func validRule() *model.AlertRule {
	return &model.AlertRule{
		Name:       "cpu high",
		ClusterID:  "cluster-001",
		MetricType: "cpu_usage",
		Threshold:  80,
		Duration:   60,
	}
}

func TestValidateRule(t *testing.T) {
	tests := []struct {
		name    string
		mutate  func(r *model.AlertRule)
		wantErr bool
	}{
		{"valid rule", func(r *model.AlertRule) {}, false},
		{"empty name", func(r *model.AlertRule) { r.Name = "" }, true},
		{"empty cluster", func(r *model.AlertRule) { r.ClusterID = "" }, true},
		{"unknown metric type", func(r *model.AlertRule) { r.MetricType = "bad" }, true},
		{"zero threshold", func(r *model.AlertRule) { r.Threshold = 0 }, true},
		{"negative threshold", func(r *model.AlertRule) { r.Threshold = -1 }, true},
		{"negative duration", func(r *model.AlertRule) { r.Duration = -1 }, true},
		{"zero duration is allowed", func(r *model.AlertRule) { r.Duration = 0 }, false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rule := validRule()
			tc.mutate(rule)

			err := validateRule(rule)

			if tc.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				if !errors.Is(err, ErrInvalidInput) {
					t.Errorf("expected ErrInvalidInput, got %v", err)
				}
			} else if err != nil {
				t.Errorf("unexpected error: %v", err)
			}
		})
	}
}
