-- Снять внешние ключи в обратном порядке их добавления в up-миграции.
ALTER TABLE comments DROP CONSTRAINT IF EXISTS fk_comments_author;
ALTER TABLE comments DROP CONSTRAINT IF EXISTS fk_comments_post;
ALTER TABLE posts DROP CONSTRAINT IF EXISTS fk_posts_author;
