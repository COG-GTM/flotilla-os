CREATE INDEX IF NOT EXISTS ix_task_idempotence_key ON task(idempotence_key) WHERE idempotence_key IS NOT NULL;
