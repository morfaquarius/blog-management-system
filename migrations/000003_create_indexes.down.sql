-- Удалить только индексы, созданные соответствующей up-миграцией.
DROP INDEX IF EXISTS idx_posts_created_at;
DROP INDEX IF EXISTS idx_comments_post_created_at;
DROP INDEX IF EXISTS idx_posts_author_created_at;
DROP INDEX IF EXISTS udx_users_email_lower;
