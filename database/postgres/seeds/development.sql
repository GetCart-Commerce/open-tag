-- Synthetic fixture for exercising the database tooling locally.
INSERT INTO open_tag.platform_metadata (name, value)
VALUES ('development_seed', 'example')
ON CONFLICT (name) DO NOTHING;
