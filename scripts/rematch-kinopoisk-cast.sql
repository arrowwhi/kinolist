-- Разовая склейка дублей актёров после перехода на состав Кинопоиска,
-- сопоставленный с TMDB.
--
-- Фильм, добавленный с Кинопоиска, раньше заводил всех актёров только с
-- kinopoisk_id, даже если тот же человек уже был в справочнике по TMDB id.
-- Скрипт сбрасывает «состав загружен» у таких фильмов; фоновая догрузка
-- (ACTOR_SYNC_INTERVAL, по умолчанию 30 минут) загрузит их состав заново
-- уже с TMDB id, и строки-дубли сольются в TMDB-строки вместе со связями и
-- подписками. Актёры, которых в TMDB нет, остаются как были. Если TMDB в
-- момент догрузки не ответил, состав сохранится без сопоставления —
-- проверочный запрос в конце покажет оставшиеся пары, скрипт можно
-- запустить ещё раз.
--
-- Запускать только после выкатки версии с сопоставлением состава, иначе
-- старая версия загрузит состав по-старому и снова пометит его загруженным:
--   psql "$POSTGRES_DSN" -f scripts/rematch-kinopoisk-cast.sql

BEGIN;

UPDATE movies m
SET cast_fetched_at = NULL
WHERE m.tmdb_id IS NULL
  AND m.kinopoisk_id IS NOT NULL
  AND EXISTS (SELECT 1 FROM movie_actors ma WHERE ma.movie_id = m.id);

COMMIT;

-- После прохода фоновой догрузки — пары, которые остались несклеенными
-- (у фильма нет IMDb id или TMDB не знает актёра под тем же именем).
-- Пустой результат — дублей больше нет.
SELECT k.id AS kinopoisk_row, t.id AS tmdb_row, k.name,
       k.original_name AS kinopoisk_original, t.original_name AS tmdb_original
FROM actors k
JOIN actors t
  ON t.tmdb_id IS NOT NULL
 AND t.id <> k.id
 AND (lower(t.name) = lower(k.name) OR lower(t.original_name) = lower(k.original_name))
WHERE k.tmdb_id IS NULL
ORDER BY k.id;
