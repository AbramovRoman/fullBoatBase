CREATE INDEX IF NOT EXISTS idx_queue_state_number ON queue (state_number);
CREATE INDEX IF NOT EXISTS idx_queue_status_created_at ON queue (status, created_at);
