-- Создаем индексы
-- Email уникален без учета регистра и краевых обычных пробелов.
CREATE UNIQUE INDEX udx_users_email_lower
    ON users (lower(btrim(email)));
CREATE INDEX idx_posts_author_created_at
    ON posts(author_id, created_at DESC, id DESC);
CREATE INDEX idx_comments_post_created_at
    ON comments(post_id, created_at ASC, id ASC);
CREATE INDEX idx_posts_created_at
    ON posts(created_at DESC, id DESC);
