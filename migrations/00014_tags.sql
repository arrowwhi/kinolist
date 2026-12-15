-- +goose Up
-- Личные теги пользователя: произвольные метки поверх коллекции
-- («Новогоднее», «С детьми»). name_key — ключ уникальности без учёта
-- регистра; его считает приложение (strings.ToLower), чтобы результат для
-- кириллицы не зависел от локали базы.
CREATE TABLE tags (
    id          BIGSERIAL PRIMARY KEY,
    user_id     BIGINT      NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    name        TEXT        NOT NULL,
    name_key    TEXT        NOT NULL,
    emoji       TEXT        NOT NULL,
    is_favorite BOOLEAN     NOT NULL DEFAULT false,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT tags_user_name_unique UNIQUE (user_id, name_key),
    CONSTRAINT tags_name_length CHECK (char_length(name) BETWEEN 1 AND 30)
);

-- Связь записи коллекции с тегом. Удаление тега или записи коллекции
-- снимает связь, сами фильмы и теги остаются.
CREATE TABLE user_movie_tags (
    user_movie_id BIGINT      NOT NULL REFERENCES user_movies (id) ON DELETE CASCADE,
    tag_id        BIGINT      NOT NULL REFERENCES tags (id) ON DELETE CASCADE,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (user_movie_id, tag_id)
);

CREATE INDEX user_movie_tags_tag_idx ON user_movie_tags (tag_id);

-- +goose Down
DROP TABLE user_movie_tags;
DROP TABLE tags;
