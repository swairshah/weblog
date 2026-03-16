-- name: ListPublishedPosts :many
SELECT id, slug, title, summary, published_at, created_at
FROM posts
WHERE published_at IS NOT NULL AND published_at <= CURRENT_TIMESTAMP
ORDER BY published_at DESC;

-- name: GetPostBySlug :one
SELECT id, slug, title, content, summary, published_at, created_at, updated_at
FROM posts
WHERE slug = ?;

-- name: CreatePost :one
INSERT INTO posts (slug, title, content, summary, published_at)
VALUES (?, ?, ?, ?, ?)
RETURNING id, slug, title, content, summary, published_at, created_at, updated_at;

-- name: UpdatePost :exec
UPDATE posts
SET title = ?, content = ?, summary = ?, published_at = ?, updated_at = CURRENT_TIMESTAMP
WHERE slug = ?;

-- name: DeletePost :exec
DELETE FROM posts WHERE slug = ?;
