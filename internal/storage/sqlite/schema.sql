-- SQLite. Замените учебную таблицу своими CREATE TABLE.
-- Используйте PRIMARY KEY, REFERENCES, NOT NULL, UNIQUE, CHECK по необходимости.

CREATE TABLE IF NOT EXISTS examples (
    id    INTEGER PRIMARY KEY,
    title TEXT NOT NULL
);

-- TODO: создайте таблицы своей предметной области.
-- Для связанных таблиц используйте REFERENCES parent_table(id).
