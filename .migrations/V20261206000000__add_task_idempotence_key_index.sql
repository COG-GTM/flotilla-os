-- Indexes md5(idempotence_key), not the raw key: the key is an unbounded varchar and btree rejects entries over ~2.7 kB.
-- TaskIdempotenceKeyCheckSQL matches on md5(idempotence_key) and on the key itself.
CREATE INDEX IF NOT EXISTS ix_task_idempotence_key ON task (md5(idempotence_key)) WHERE idempotence_key IS NOT NULL;
