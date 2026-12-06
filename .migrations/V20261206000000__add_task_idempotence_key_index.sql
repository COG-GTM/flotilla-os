-- Hash, not btree: idempotence_key is an unbounded varchar and btree rejects entries over ~2.7 kB.
CREATE INDEX IF NOT EXISTS ix_task_idempotence_key ON task USING hash (idempotence_key) WHERE idempotence_key IS NOT NULL;
