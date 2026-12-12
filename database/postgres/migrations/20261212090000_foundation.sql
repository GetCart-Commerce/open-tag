-- +goose Up
CREATE SCHEMA open_tag;

CREATE TABLE open_tag.platform_metadata (
    name text PRIMARY KEY,
    value text NOT NULL
);

-- +goose Down
DROP TABLE open_tag.platform_metadata;
DROP SCHEMA open_tag;
