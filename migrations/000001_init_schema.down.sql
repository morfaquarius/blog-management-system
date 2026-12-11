-- Откат первой версии удаляет только таблицы блога; сначала удаляются дочерние.
DROP TABLE IF EXISTS comments;
DROP TABLE IF EXISTS posts;
DROP TABLE IF EXISTS users;
