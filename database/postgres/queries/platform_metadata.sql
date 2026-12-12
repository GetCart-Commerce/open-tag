-- name: GetPlatformMetadata :one
SELECT value
FROM open_tag.platform_metadata
WHERE name = $1;
