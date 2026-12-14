-- +goose Up
CREATE TABLE IF NOT EXISTS vacancies (
    id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    sobes_id          VARCHAR NOT NULL UNIQUE,
    vacancy_id_number BIGINT,
    name              VARCHAR NOT NULL,
    source_status     VARCHAR,
    city              VARCHAR,
    salary_min        BIGINT,
    salary_max        BIGINT,
    currency_code     VARCHAR,
    schedule          VARCHAR,
    employment        VARCHAR,
    experience        VARCHAR,
    type              VARCHAR,
    published_at      TIMESTAMPTZ,
    raw               JSONB NOT NULL,
    content_hash      VARCHAR NOT NULL,
    local_status      VARCHAR NOT NULL DEFAULT 'ACTIVE',
    synced_at         TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    archived_at       TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_vacancies_local_status ON vacancies (local_status);

-- +goose Down
