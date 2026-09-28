-- 骨架基线。业务表在后续迁移里加，不在这一版建壁纸或会话表。
CREATE TABLE IF NOT EXISTS schema_meta (
    key TEXT PRIMARY KEY,
    value TEXT NOT NULL
);

INSERT INTO schema_meta (key, value) VALUES ('skeleton', '1')
ON CONFLICT (key) DO NOTHING;
