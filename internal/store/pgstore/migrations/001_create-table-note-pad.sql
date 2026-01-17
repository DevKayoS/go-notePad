-- Write your migrate up statements here

CREATE TABLE notepad(
    id BIGSERIAL PRIMARY KEY,
    title VARCHAR(500) NOT NULL,
    content TEXT,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

---- create above / drop below ----

DROP TABLE IF EXISTS notepad;

-- Write your migrate down statements here. If this migration is irreversible
-- Then delete the separator line above.
