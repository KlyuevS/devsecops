DROP TABLE IF EXISTS posts;

CREATE TABLE posts(
    id SERIAL PRIMARY KEY,
    responsible_id INTEGER NOT NULL,
    responsible_name TEXT NOT NULL,
    context TEXT NOT NULL,
    assigned_at BIGINT NOT NULL,
    due_date BIGINT NOT NULL
);

INSERT INTO posts(id, responsible_id, responsible_name, context, assigned_at, due_date) VALUES (0, 0, 'Дима', 'Тестовый текст', 0, 0);