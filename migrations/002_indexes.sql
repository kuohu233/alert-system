CREATE INDEX IF NOT EXISTS idx_events_fired_at
    ON alert_events (fired_at DESC);

CREATE INDEX IF NOT EXISTS idx_events_rule_fired
    ON alert_events (rule_id, fired_at DESC);

CREATE INDEX IF NOT EXISTS idx_events_cluster_fired
    ON alert_events (cluster_id, fired_at DESC);