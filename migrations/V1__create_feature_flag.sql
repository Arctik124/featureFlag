CREATE TABLE feature_flags
(
    id          uuid primary key        default gen_random_uuid(),
    key         varchar unique not null,
    description text,
    enabled     bool                    default false,
    created_at  timestampz     not null default now(),
    updated_at  timestampz
)