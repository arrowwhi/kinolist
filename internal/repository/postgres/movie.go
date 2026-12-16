package postgres

import (
	"context"
	"fmt"
	"strings"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"

	"github.com/arrowwhi/kinolist/internal/domain/movie"
	"github.com/arrowwhi/kinolist/internal/domain/tag"
	"github.com/arrowwhi/kinolist/pkg/transactions"
)

type MovieRepository struct {
	tx *transactions.Manager
}

func NewMovieRepository(tx *transactions.Manager) *MovieRepository {
	return &MovieRepository{tx: tx}
}

// Upsert сохраняет карточку фильма в общий каталог и переписывает её жанры.
// Каталог общий для всех пользователей, поэтому повторное добавление того же
// фильма обновляет данные, а не создаёт дубль.
func (r *MovieRepository) Upsert(ctx context.Context, m movie.Movie) (saved movie.Movie, err error) {
	ctx = queryName(ctx, "movie.upsert")

	if _, ok := r.tx.Querier(ctx).(pgx.Tx); ok {
		return r.upsert(ctx, m)
	}
	ctx, err = r.tx.BeginTransaction(ctx)
	if err != nil {
		return saved, err
	}
	defer r.tx.FinishTransaction(ctx, &err)
	return r.upsert(ctx, m)
}

func (r *MovieRepository) upsert(ctx context.Context, m movie.Movie) (movie.Movie, error) {
	ctx = queryName(ctx, "movie.upsert")

	q := r.tx.Querier(ctx)
	m.MediaType = m.MediaType.Normalize()
	if !m.MediaType.Valid() {
		return movie.Movie{}, movie.ErrInvalidMediaType
	}
	if m.MediaType == movie.MediaMovie {
		m.SeasonCount = nil
	} else {
		m.RuntimeMin = 0
	}
	if m.Rating != 0 && m.RatingProvider == "" {
		if m.TMDBID != 0 {
			m.RatingProvider = movie.ProviderTMDB
		} else {
			m.RatingProvider = movie.ProviderKinopoisk
		}
	}
	if m.Rating == 0 {
		m.RatingProvider = ""
		m.RatingVoteCount = nil
	}

	const upsertTMDB = `
		INSERT INTO movies (tmdb_id, kinopoisk_id, title, original_title, release_year,
		                    overview, poster_path, runtime_min, rating, rating_provider, rating_vote_count, media_type, season_count)
		VALUES ($1, nullif($2, 0), $3, $4, nullif($5, 0)::smallint, $6, $7, nullif($8, 0)::smallint, nullif($9::numeric, 0), nullif($10, ''), $11, $12, $13)
		ON CONFLICT (media_type, tmdb_id) DO UPDATE
		SET season_count = coalesce(EXCLUDED.season_count,movies.season_count),
 title          = EXCLUDED.title,
		    original_title = EXCLUDED.original_title,
		    release_year   = EXCLUDED.release_year,
		    overview       = EXCLUDED.overview,
		    poster_path    = EXCLUDED.poster_path,
		    runtime_min    = coalesce(EXCLUDED.runtime_min, movies.runtime_min),
		    rating         = coalesce(EXCLUDED.rating, movies.rating),
     rating_provider = CASE WHEN EXCLUDED.rating IS NOT NULL THEN EXCLUDED.rating_provider ELSE movies.rating_provider END,
     rating_vote_count = CASE WHEN EXCLUDED.rating IS NULL THEN movies.rating_vote_count
       WHEN EXCLUDED.rating_provider = movies.rating_provider THEN coalesce(EXCLUDED.rating_vote_count, movies.rating_vote_count)
       ELSE EXCLUDED.rating_vote_count END,
		    kinopoisk_id   = coalesce(EXCLUDED.kinopoisk_id, movies.kinopoisk_id),
		    updated_at     = now()
 WHERE movies.media_type=EXCLUDED.media_type
		RETURNING id, coalesce(runtime_min, 0), coalesce(rating, 0), coalesce(rating_provider, ''), rating_vote_count, season_count, directors_fetched_at IS NOT NULL, cast_fetched_at IS NOT NULL`

	const upsertKinopoisk = `
		INSERT INTO movies (tmdb_id, kinopoisk_id, title, original_title, release_year,
		                    overview, poster_path, runtime_min, rating, rating_provider, rating_vote_count, media_type, season_count)
		VALUES (nullif($1, 0), $2, $3, $4, nullif($5, 0)::smallint, $6, $7, nullif($8, 0)::smallint, nullif($9::numeric, 0), nullif($10, ''), $11, $12, $13)
		ON CONFLICT (kinopoisk_id) DO UPDATE
		SET season_count = coalesce(EXCLUDED.season_count,movies.season_count),
 title          = EXCLUDED.title,
		    original_title = EXCLUDED.original_title,
		    release_year   = EXCLUDED.release_year,
		    overview       = EXCLUDED.overview,
		    poster_path    = EXCLUDED.poster_path,
		    runtime_min    = coalesce(EXCLUDED.runtime_min, movies.runtime_min),
		    rating         = coalesce(EXCLUDED.rating, movies.rating),
     rating_provider = CASE WHEN EXCLUDED.rating IS NOT NULL THEN EXCLUDED.rating_provider ELSE movies.rating_provider END,
     rating_vote_count = CASE WHEN EXCLUDED.rating IS NULL THEN movies.rating_vote_count
       WHEN EXCLUDED.rating_provider = movies.rating_provider THEN coalesce(EXCLUDED.rating_vote_count, movies.rating_vote_count)
       ELSE EXCLUDED.rating_vote_count END,
		    tmdb_id        = coalesce(EXCLUDED.tmdb_id, movies.tmdb_id),
		    updated_at     = now()
 WHERE movies.media_type=EXCLUDED.media_type
		RETURNING id, coalesce(runtime_min, 0), coalesce(rating, 0), coalesce(rating_provider, ''), rating_vote_count, season_count, directors_fetched_at IS NOT NULL, cast_fetched_at IS NOT NULL`

	stmt := upsertTMDB
	if m.TMDBID == 0 {
		if m.KinopoiskID == 0 {
			return movie.Movie{}, fmt.Errorf("upsert movie: %w", errNoExternalID)
		}
		stmt = upsertKinopoisk
	}

	var id int64
	var previouslyLoaded, castPreviouslyLoaded bool
	err := q.QueryRow(ctx, stmt,
		m.TMDBID, m.KinopoiskID, m.Title, m.OriginalTitle, m.Year,
		m.Overview, m.PosterPath, m.RuntimeMin, m.Rating, m.RatingProvider, m.RatingVoteCount, m.MediaType, m.SeasonCount,
	).Scan(&id, &m.RuntimeMin, &m.Rating, &m.RatingProvider, &m.RatingVoteCount, &m.SeasonCount, &previouslyLoaded, &castPreviouslyLoaded)
	if err != nil {
		return movie.Movie{}, fmt.Errorf("upsert movie: %w", err)
	}

	m.ID = id

	if err := r.replaceGenres(ctx, id, m.Genres); err != nil {
		return movie.Movie{}, err
	}

	if m.DirectorsLoaded {
		if err := r.replaceDirectors(ctx, m.ID, m.Directors); err != nil {
			return movie.Movie{}, err
		}
	}
	directors, err := r.directorsForMovies(ctx, []int64{m.ID})
	if err != nil {
		return movie.Movie{}, err
	}
	m.Directors = directors[m.ID]
	m.DirectorsLoaded = m.DirectorsLoaded || previouslyLoaded

	// Ошибка получения титров (CastLoaded=false) не стирает известный состав.
	if m.CastLoaded {
		if err := r.replaceCast(ctx, m.ID, m.Cast); err != nil {
			return movie.Movie{}, err
		}
	}
	cast, err := r.castForMovies(ctx, []int64{m.ID})
	if err != nil {
		return movie.Movie{}, err
	}
	m.Cast = cast[m.ID]
	m.CastLoaded = m.CastLoaded || castPreviouslyLoaded
	return m, nil
}

func (r *MovieRepository) replaceGenres(ctx context.Context, movieID int64, genres []movie.Genre) error {
	ctx = queryName(ctx, "movie.replace_genres")

	q := r.tx.Querier(ctx)

	if _, err := q.Exec(ctx, `DELETE FROM movie_genres WHERE movie_id = $1`, movieID); err != nil {
		return fmt.Errorf("clear movie genres: %w", err)
	}
	if len(genres) == 0 {
		return nil
	}

	ins := builder.Insert("movie_genres").Columns("movie_id", "genre_id")
	for _, g := range genres {
		ins = ins.Values(movieID, g.ID)
	}
	sql, args, err := ins.Suffix("ON CONFLICT DO NOTHING").ToSql()
	if err != nil {
		return fmt.Errorf("build movie genres insert: %w", err)
	}
	if _, err := q.Exec(ctx, sql, args...); err != nil {
		return fmt.Errorf("insert movie genres: %w", err)
	}

	return nil
}

func (r *MovieRepository) GetByTMDBID(ctx context.Context, tmdbID int32, mediaTypes ...movie.MediaType) (movie.Movie, error) {
	ctx = queryName(ctx, "movie.get_by_tmdb_id")

	const q = `
		SELECT ` + movieColumns + `
		FROM movies m
		WHERE m.tmdb_id = $1 AND m.media_type=$2`

	mt := movie.MediaMovie
	if len(mediaTypes) > 0 {
		mt = mediaTypes[0]
	}
	if !mt.Valid() {
		return movie.Movie{}, movie.ErrInvalidMediaType
	}
	m, err := scanMovie(r.tx.Querier(ctx).QueryRow(ctx, q, tmdbID, mt))
	if err != nil {
		if isNoRows(err) {
			return movie.Movie{}, movie.ErrNotFound
		}
		return movie.Movie{}, fmt.Errorf("get movie by tmdb id: %w", err)
	}

	genres, err := r.genresForMovies(ctx, []int64{m.ID})
	if err != nil {
		return movie.Movie{}, err
	}
	m.Genres = genres[m.ID]

	directors, err := r.directorsForMovies(ctx, []int64{m.ID})
	if err != nil {
		return movie.Movie{}, err
	}
	m.Directors = directors[m.ID]

	cast, err := r.castForMovies(ctx, []int64{m.ID})
	if err != nil {
		return movie.Movie{}, err
	}
	m.Cast = cast[m.ID]
	return m, nil
}

// CatalogMark находит работу каталога в общем справочнике и в коллекции
// пользователя. Отсутствие — не ошибка: возвращаются нули.
func (r *MovieRepository) CatalogMark(ctx context.Context, userID int64, provider movie.Provider, externalID int32, mt movie.MediaType) (movie.CatalogMark, error) {
	ctx = queryName(ctx, "movie.catalog_mark")

	// Имя колонки выбирается из проверенного провайдера, пользовательская
	// строка в запрос не попадает.
	var column string
	switch provider {
	case movie.ProviderTMDB:
		column = "m.tmdb_id"
	case movie.ProviderKinopoisk:
		column = "m.kinopoisk_id"
	default:
		return movie.CatalogMark{}, movie.ErrProviderUnavailable
	}
	mt = mt.Normalize()
	if !mt.Valid() {
		return movie.CatalogMark{}, movie.ErrInvalidMediaType
	}

	q := `
		SELECT m.id, coalesce(um.id, 0), coalesce(um.status, ''), coalesce(um.user_rating, 0)
		FROM movies m
		LEFT JOIN user_movies um ON um.movie_id = m.id AND um.user_id = $1
		WHERE ` + column + ` = $2 AND m.media_type = $3`

	var mark movie.CatalogMark
	err := r.tx.Querier(ctx).QueryRow(ctx, q, userID, externalID, mt).
		Scan(&mark.MovieID, &mark.UserMovieID, &mark.Status, &mark.UserRating)
	if err != nil {
		if isNoRows(err) {
			return movie.CatalogMark{}, nil
		}
		return movie.CatalogMark{}, fmt.Errorf("get catalog mark: %w", err)
	}
	return mark, nil
}

// Add кладёт фильм в коллекцию пользователя. Повторное добавление —
// не ошибка инфраструктуры, а доменное состояние ErrAlreadyInCollection.
func (r *MovieRepository) Add(ctx context.Context, um movie.UserMovie) (movie.UserMovie, error) {
	ctx = queryName(ctx, "movie.add")

	// ON CONFLICT DO NOTHING вместо перехвата 23505: нарушение уникальности
	// внутри транзакции переводит её в aborted, и все последующие запросы
	// падают уже с ошибкой драйвера, затирая доменную ErrAlreadyInCollection.
	const q = `
		INSERT INTO user_movies (user_id, movie_id, status, source, source_url, user_rating, note, review, watched_at)
 VALUES ($1, $2, $3, $4, $5, nullif($6, 0), $7, $8, CASE WHEN $3 = 'watched' THEN now() ELSE NULL END)
		ON CONFLICT (user_id, movie_id) DO NOTHING
		RETURNING id, added_at, watched_at`

	status := um.Status
	if status == "" {
		status = movie.StatusWantToWatch
	}
	source := um.Source
	if source == "" {
		source = movie.SourceManual
	}

	err := r.tx.Querier(ctx).
		QueryRow(ctx, q, um.UserID, um.Movie.ID, status, source, um.SourceURL, um.UserRating, um.Note, um.Review).
		Scan(&um.ID, &um.AddedAt, &um.WatchedAt)
	if err != nil {
		if isNoRows(err) || isUniqueViolation(err) {
			var existingID int64
			if e := r.tx.Querier(ctx).QueryRow(ctx, "SELECT id FROM user_movies WHERE user_id=$1 AND movie_id=$2", um.UserID, um.Movie.ID).Scan(&existingID); e != nil {
				return movie.UserMovie{}, fmt.Errorf("find duplicate: %w", e)
			}
			return movie.UserMovie{}, &movie.AlreadyInCollectionError{UserMovieID: existingID}
		}
		return movie.UserMovie{}, fmt.Errorf("add movie to collection: %w", err)
	}

	um.Status = status
	um.Source = source

	return um, nil
}

func (r *MovieRepository) Get(ctx context.Context, userID, userMovieID int64) (movie.UserMovie, error) {
	ctx = queryName(ctx, "movie.get")

	sql, args, err := r.selectUserMovies().
		Where(squirrel.Eq{"um.user_id": userID, "um.id": userMovieID}).
		ToSql()
	if err != nil {
		return movie.UserMovie{}, fmt.Errorf("build get user movie: %w", err)
	}

	um, err := scanUserMovie(r.tx.Querier(ctx).QueryRow(ctx, sql, args...))
	if err != nil {
		if isNoRows(err) {
			return movie.UserMovie{}, movie.ErrNotFound
		}
		return movie.UserMovie{}, fmt.Errorf("get user movie: %w", err)
	}

	genres, err := r.genresForMovies(ctx, []int64{um.Movie.ID})
	if err != nil {
		return movie.UserMovie{}, err
	}
	um.Movie.Genres = genres[um.Movie.ID]
	directors, err := r.directorsForMovies(ctx, []int64{um.Movie.ID})
	if err != nil {
		return movie.UserMovie{}, err
	}
	um.Movie.Directors = directors[um.Movie.ID]
	cast, err := r.castForMovies(ctx, []int64{um.Movie.ID})
	if err != nil {
		return movie.UserMovie{}, err
	}
	um.Movie.Cast = cast[um.Movie.ID]
	tags, err := r.tagsForUserMovies(ctx, []int64{um.ID})
	if err != nil {
		return movie.UserMovie{}, err
	}
	um.Tags = tags[um.ID]

	return um, nil
}

// LockUserMovie берёт блокировку записи коллекции до конца транзакции:
// параллельные изменения её связей выполняются по очереди. Заодно проверяет
// владение — чужая или несуществующая запись даёт movie.ErrNotFound.
func (r *MovieRepository) LockUserMovie(ctx context.Context, userID, userMovieID int64) error {
	ctx = queryName(ctx, "movie.lock_user_movie")

	var id int64
	err := r.tx.Querier(ctx).
		QueryRow(ctx, `SELECT id FROM user_movies WHERE id = $1 AND user_id = $2 FOR UPDATE`, userMovieID, userID).
		Scan(&id)
	if err != nil {
		if isNoRows(err) {
			return movie.ErrNotFound
		}
		return fmt.Errorf("lock user movie: %w", err)
	}
	return nil
}

func (r *MovieRepository) List(ctx context.Context, f movie.Filter) ([]movie.UserMovie, error) {
	ctx = queryName(ctx, "movie.list")

	f = f.Normalize()

	q := r.applyFilter(r.selectUserMovies(), f).
		OrderBy(orderClause(f)).
		Limit(uint64(f.Limit)).  //nolint:gosec // Limit/Offset нормализованы Filter.Normalize и неотрицательны
		Offset(uint64(f.Offset)) //nolint:gosec // Limit/Offset нормализованы Filter.Normalize и неотрицательны

	sql, args, err := q.ToSql()
	if err != nil {
		return nil, fmt.Errorf("build list user movies: %w", err)
	}

	rows, err := r.tx.Querier(ctx).Query(ctx, sql, args...)
	if err != nil {
		return nil, fmt.Errorf("list user movies: %w", err)
	}
	defer rows.Close()

	items := make([]movie.UserMovie, 0, f.Limit)
	movieIDs := make([]int64, 0, f.Limit)
	userMovieIDs := make([]int64, 0, f.Limit)
	for rows.Next() {
		um, err := scanUserMovie(rows)
		if err != nil {
			return nil, fmt.Errorf("scan user movie: %w", err)
		}
		items = append(items, um)
		movieIDs = append(movieIDs, um.Movie.ID)
		userMovieIDs = append(userMovieIDs, um.ID)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate user movies: %w", err)
	}

	// Жанры добираются одним запросом на страницу, а не по фильму:
	// иначе список из 50 карточек давал бы 51 обращение к базе.
	genres, err := r.genresForMovies(ctx, movieIDs)
	if err != nil {
		return nil, err
	}
	directors, err := r.directorsForMovies(ctx, movieIDs)
	if err != nil {
		return nil, err
	}
	cast, err := r.castForMovies(ctx, movieIDs)
	if err != nil {
		return nil, err
	}
	tags, err := r.tagsForUserMovies(ctx, userMovieIDs)
	if err != nil {
		return nil, err
	}
	for i := range items {
		items[i].Tags = tags[items[i].ID]
		items[i].Movie.Directors = directors[items[i].Movie.ID]
		items[i].Movie.Cast = cast[items[i].Movie.ID]
		items[i].Movie.Genres = genres[items[i].Movie.ID]
	}

	return items, nil
}

func (r *MovieRepository) Count(ctx context.Context, f movie.Filter) (int, error) {
	ctx = queryName(ctx, "movie.count")

	base := builder.Select("count(*)").
		From("user_movies um").
		Join("movies m ON m.id = um.movie_id")

	sql, args, err := r.applyFilter(base, f).ToSql()
	if err != nil {
		return 0, fmt.Errorf("build count user movies: %w", err)
	}

	var total int
	if err := r.tx.Querier(ctx).QueryRow(ctx, sql, args...).Scan(&total); err != nil {
		return 0, fmt.Errorf("count user movies: %w", err)
	}

	return total, nil
}

func (r *MovieRepository) Update(ctx context.Context, userID, userMovieID int64, upd movie.Update) (movie.UserMovie, error) {
	ctx = queryName(ctx, "movie.update")

	q := builder.Update("user_movies").
		Where(squirrel.Eq{"user_id": userID, "id": userMovieID})

	changed := false
	if upd.Status != nil {
		q = q.Set("status", *upd.Status)
		// watched_at ставится вместе со статусом, чтобы «когда посмотрел»
		// нельзя было рассинхронизировать с самим фактом просмотра.
		if *upd.Status == movie.StatusWatched {
			q = q.Set("watched_at", squirrel.Expr("coalesce(watched_at, now())"))
		} else {
			q = q.Set("watched_at", nil)
		}
		changed = true
	}
	if upd.UserRating != nil {
		if *upd.UserRating == 0 {
			q = q.Set("user_rating", nil)
		} else {
			q = q.Set("user_rating", *upd.UserRating)
		}
		changed = true
	}
	if upd.Note != nil {
		q = q.Set("note", *upd.Note)
		changed = true
	}
	if upd.Review != nil {
		q = q.Set("review", *upd.Review)
		changed = true
	}
	if !changed {
		return r.Get(ctx, userID, userMovieID)
	}

	sql, args, err := q.Suffix("RETURNING id").ToSql()
	if err != nil {
		return movie.UserMovie{}, fmt.Errorf("build update user movie: %w", err)
	}

	var id int64
	if err := r.tx.Querier(ctx).QueryRow(ctx, sql, args...).Scan(&id); err != nil {
		if isNoRows(err) {
			return movie.UserMovie{}, movie.ErrNotFound
		}
		if hasCode(err, codeCheckViolation) {
			return movie.UserMovie{}, movie.ErrInvalidStatus
		}
		return movie.UserMovie{}, fmt.Errorf("update user movie: %w", err)
	}

	return r.Get(ctx, userID, userMovieID)
}

func (r *MovieRepository) Delete(ctx context.Context, userID, userMovieID int64) error {
	ctx = queryName(ctx, "movie.delete")

	const q = `DELETE FROM user_movies WHERE user_id = $1 AND id = $2`

	tag, err := r.tx.Querier(ctx).Exec(ctx, q, userID, userMovieID)
	if err != nil {
		return fmt.Errorf("delete user movie: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return movie.ErrNotFound
	}

	return nil
}

func (r *MovieRepository) ListGenres(ctx context.Context) ([]movie.Genre, error) {
	ctx = queryName(ctx, "movie.list_genres")

	const q = `SELECT id, tmdb_id, name_ru, name_en FROM genres ORDER BY name_ru`

	rows, err := r.tx.Querier(ctx).Query(ctx, q)
	if err != nil {
		return nil, fmt.Errorf("list genres: %w", err)
	}
	defer rows.Close()

	return collectGenres(rows)
}

func (r *MovieRepository) GenresByTMDBIDs(ctx context.Context, tmdbIDs []int32) ([]movie.Genre, error) {
	ctx = queryName(ctx, "movie.genres_by_tmdb_ids")

	if len(tmdbIDs) == 0 {
		return nil, nil
	}

	const q = `SELECT id, tmdb_id, name_ru, name_en FROM genres WHERE tmdb_id = ANY($1)`

	rows, err := r.tx.Querier(ctx).Query(ctx, q, tmdbIDs)
	if err != nil {
		return nil, fmt.Errorf("genres by tmdb ids: %w", err)
	}
	defer rows.Close()

	return collectGenres(rows)
}

// GenresByExternalNames резолвит жанры стороннего источника через таблицу
// маппинга: без неё «фантастика» из Кинопоиска и Science Fiction из TMDB
// оказались бы разными жанрами.
func (r *MovieRepository) GenresByExternalNames(ctx context.Context, p movie.Provider, names []string) ([]movie.Genre, error) {
	ctx = queryName(ctx, "movie.genres_by_external_names")

	if len(names) == 0 {
		return nil, nil
	}

	lowered := make([]string, 0, len(names))
	for _, n := range names {
		lowered = append(lowered, strings.ToLower(strings.TrimSpace(n)))
	}

	const q = `
		SELECT DISTINCT g.id, g.tmdb_id, g.name_ru, g.name_en
		FROM genres g
		JOIN genre_external_map gem ON gem.genre_id = g.id
		WHERE gem.source = $1 AND lower(gem.external_name) = ANY($2)`

	rows, err := r.tx.Querier(ctx).Query(ctx, q, string(p), lowered)
	if err != nil {
		return nil, fmt.Errorf("genres by external names: %w", err)
	}
	defer rows.Close()

	return collectGenres(rows)
}

func (r *MovieRepository) genresForMovies(ctx context.Context, movieIDs []int64) (map[int64][]movie.Genre, error) {
	ctx = queryName(ctx, "movie.genres_for_movies")

	out := make(map[int64][]movie.Genre, len(movieIDs))
	if len(movieIDs) == 0 {
		return out, nil
	}

	const q = `
		SELECT mg.movie_id, g.id, g.tmdb_id, g.name_ru, g.name_en
		FROM movie_genres mg
		JOIN genres g ON g.id = mg.genre_id
		WHERE mg.movie_id = ANY($1)
		ORDER BY g.name_ru`

	rows, err := r.tx.Querier(ctx).Query(ctx, q, movieIDs)
	if err != nil {
		return nil, fmt.Errorf("genres for movies: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var movieID int64
		var g movie.Genre
		if err := rows.Scan(&movieID, &g.ID, &g.TMDBID, &g.NameRU, &g.NameEN); err != nil {
			return nil, fmt.Errorf("scan movie genre: %w", err)
		}
		out[movieID] = append(out[movieID], g)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate movie genres: %w", err)
	}

	return out, nil
}

// tagsForUserMovies добирает теги страницы одним запросом. Порядок — как в
// списке тегов: избранные, затем по числу фильмов с тегом, затем по названию.
func (r *MovieRepository) tagsForUserMovies(ctx context.Context, userMovieIDs []int64) (map[int64][]tag.Tag, error) {
	ctx = queryName(ctx, "movie.tags_for_user_movies")

	out := make(map[int64][]tag.Tag, len(userMovieIDs))
	if len(userMovieIDs) == 0 {
		return out, nil
	}

	const q = `
		SELECT umt.user_movie_id, t.id, t.user_id, t.name, t.emoji, t.is_favorite
		FROM user_movie_tags umt
		JOIN tags t ON t.id = umt.tag_id
		CROSS JOIN LATERAL (
			SELECT count(*) AS n
			FROM user_movie_tags x
			JOIN user_movies um ON um.id = x.user_movie_id
			WHERE x.tag_id = t.id AND um.status IN ('want_to_watch', 'watched')
		) c
		WHERE umt.user_movie_id = ANY($1)
		ORDER BY umt.user_movie_id, t.is_favorite DESC, c.n DESC, t.name_key, t.id`

	rows, err := r.tx.Querier(ctx).Query(ctx, q, userMovieIDs)
	if err != nil {
		return nil, fmt.Errorf("tags for user movies: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var userMovieID int64
		var t tag.Tag
		if err := rows.Scan(&userMovieID, &t.ID, &t.UserID, &t.Name, &t.Emoji, &t.IsFavorite); err != nil {
			return nil, fmt.Errorf("scan user movie tag: %w", err)
		}
		out[userMovieID] = append(out[userMovieID], t)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate user movie tags: %w", err)
	}

	return out, nil
}

func (r *MovieRepository) selectUserMovies() squirrel.SelectBuilder {
	return builder.Select(
		"um.id", "um.user_id", "um.status", "coalesce(um.user_rating, 0)", "um.note", "um.review",
		"um.source", "um.source_url", "um.added_at", "um.watched_at",
		"m.id", "coalesce(m.tmdb_id, 0)", "coalesce(m.kinopoisk_id, 0)",
		"m.title", "m.original_title", "coalesce(m.release_year, 0)",
		"m.overview", "m.poster_path", "coalesce(m.runtime_min, 0)", "coalesce(m.rating, 0)", "coalesce(m.rating_provider, '')", "m.rating_vote_count",
		"m.media_type", "m.season_count", "m.created_at", "m.updated_at", "m.directors_fetched_at IS NOT NULL", "m.cast_fetched_at IS NOT NULL",
	).
		From("user_movies um").
		Join("movies m ON m.id = um.movie_id")
}

func (r *MovieRepository) applyFilter(q squirrel.SelectBuilder, f movie.Filter) squirrel.SelectBuilder {
	q = q.Where(squirrel.Eq{"um.user_id": f.UserID})

	if f.MediaType != "" {
		q = q.Where(squirrel.Eq{"m.media_type": f.MediaType})
	}
	if f.Status != "" {
		q = q.Where(squirrel.Eq{"um.status": f.Status})
	}
	if len(f.DirectorIDs) > 0 {
		q = q.Where("EXISTS (SELECT 1 FROM movie_directors md WHERE md.movie_id=m.id AND md.director_id=ANY(?))", f.DirectorIDs)
	}
	if len(f.TagIDs) > 0 {
		q = q.Where("EXISTS (SELECT 1 FROM user_movie_tags umt WHERE umt.user_movie_id = um.id AND umt.tag_id = ANY(?))", f.TagIDs)
	}
	if len(f.GenreIDs) > 0 {
		q = q.Where(
			"EXISTS (SELECT 1 FROM movie_genres mg WHERE mg.movie_id = m.id AND mg.genre_id = ANY(?))",
			f.GenreIDs,
		)
	}
	if q2 := strings.TrimSpace(f.Query); q2 != "" {
		pattern := "%" + strings.ToLower(q2) + "%"
		q = q.Where(squirrel.Or{
			squirrel.Expr("lower(m.title) LIKE ?", pattern),
			squirrel.Expr("lower(m.original_title) LIKE ?", pattern),
		})
	}

	return q
}

// orderClause собирается только из проверенных значений SortBy —
// пользовательская строка сюда попасть не может.
func orderClause(f movie.Filter) string {
	dir := "ASC"
	if f.Desc {
		dir = "DESC"
	}

	switch f.SortBy {
	case movie.SortByUserRating:
		return "um.user_rating " + dir + " NULLS LAST, um.id DESC"
	case movie.SortByWatchedAt:
		return "um.watched_at " + dir + " NULLS LAST, um.id DESC"
	case movie.SortByTitle:
		return "m.title " + dir + ", um.id DESC"
	case movie.SortByYear:
		return "m.release_year " + dir + " NULLS LAST, um.id DESC"
	case movie.SortByRating:
		return "m.rating " + dir + " NULLS LAST, um.id DESC"
	default:
		return "um.added_at " + dir + ", um.id DESC"
	}
}

func collectGenres(rows pgx.Rows) ([]movie.Genre, error) {
	var out []movie.Genre
	for rows.Next() {
		var g movie.Genre
		if err := rows.Scan(&g.ID, &g.TMDBID, &g.NameRU, &g.NameEN); err != nil {
			return nil, fmt.Errorf("scan genre: %w", err)
		}
		out = append(out, g)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate genres: %w", err)
	}
	return out, nil
}

const movieColumns = `
	m.id, coalesce(m.tmdb_id, 0), coalesce(m.kinopoisk_id, 0),
	m.title, m.original_title, coalesce(m.release_year, 0),
	m.overview, m.poster_path, coalesce(m.runtime_min, 0), coalesce(m.rating, 0), coalesce(m.rating_provider, ''), m.rating_vote_count,
	m.media_type, m.season_count, m.created_at, m.updated_at, m.directors_fetched_at IS NOT NULL, m.cast_fetched_at IS NOT NULL`

func scanMovie(row scanner) (movie.Movie, error) {
	var m movie.Movie
	err := row.Scan(
		&m.ID, &m.TMDBID, &m.KinopoiskID, &m.Title, &m.OriginalTitle, &m.Year,
		&m.Overview, &m.PosterPath, &m.RuntimeMin, &m.Rating, &m.RatingProvider, &m.RatingVoteCount, &m.MediaType, &m.SeasonCount, &m.CreatedAt, &m.UpdatedAt, &m.DirectorsLoaded, &m.CastLoaded,
	)
	return m, err
}

func scanUserMovie(row scanner) (movie.UserMovie, error) {
	var um movie.UserMovie
	err := row.Scan(
		&um.ID, &um.UserID, &um.Status, &um.UserRating, &um.Note, &um.Review,
		&um.Source, &um.SourceURL, &um.AddedAt, &um.WatchedAt,
		&um.Movie.ID, &um.Movie.TMDBID, &um.Movie.KinopoiskID,
		&um.Movie.Title, &um.Movie.OriginalTitle, &um.Movie.Year,
		&um.Movie.Overview, &um.Movie.PosterPath, &um.Movie.RuntimeMin, &um.Movie.Rating, &um.Movie.RatingProvider, &um.Movie.RatingVoteCount, &um.Movie.MediaType, &um.Movie.SeasonCount,
		&um.Movie.CreatedAt, &um.Movie.UpdatedAt, &um.Movie.DirectorsLoaded, &um.Movie.CastLoaded,
	)
	return um, err
}

// Summary deliberately excludes search and pagination.
func (r *MovieRepository) Summary(ctx context.Context, f movie.Filter) (movie.Summary, error) {
	ctx = queryName(ctx, "movie.summary")

	f.Query = ""
	q := builder.Select("count(*)", "count(um.user_rating) FILTER (WHERE um.status = 'watched')", "round(avg(um.user_rating) FILTER (WHERE um.status = 'watched'), 1)").From("user_movies um").Join("movies m ON m.id = um.movie_id")
	sql, args, err := r.applyFilter(q, f).ToSql()
	if err != nil {
		return movie.Summary{}, fmt.Errorf("build summary: %w", err)
	}
	var s movie.Summary
	if err := r.tx.Querier(ctx).QueryRow(ctx, sql, args...).Scan(&s.MovieCount, &s.RatedCount, &s.AverageUserRating); err != nil {
		return s, fmt.Errorf("collection summary: %w", err)
	}
	return s, nil
}

func (r *MovieRepository) CollectionGenres(ctx context.Context, userID int64, mediaTypes ...movie.MediaType) ([]movie.GenreStats, error) {
	ctx = queryName(ctx, "movie.collection_genres")

	var mt movie.MediaType
	if len(mediaTypes) > 0 {
		mt = mediaTypes[0]
	}
	return r.CollectionGenresFiltered(ctx, movie.Filter{UserID: userID, MediaType: mt})
}

func (r *MovieRepository) CollectionGenresFiltered(ctx context.Context, f movie.Filter) ([]movie.GenreStats, error) {
	ctx = queryName(ctx, "movie.collection_genres_filtered")

	if f.MediaType != "" && !f.MediaType.Valid() {
		return nil, movie.ErrInvalidMediaType
	}
	const q = `SELECT g.id, g.tmdb_id, g.name_ru, g.name_en,
 count(*) FILTER (WHERE um.status='want_to_watch'), count(*) FILTER (WHERE um.status='watched')
 FROM genres g JOIN movie_genres mg ON mg.genre_id=g.id
 JOIN user_movies um ON um.movie_id=mg.movie_id JOIN movies m ON m.id=mg.movie_id
 WHERE um.user_id=$1 AND ($2='' OR m.media_type=$2)
 AND (cardinality($3::bigint[])=0 OR EXISTS (SELECT 1 FROM movie_directors md WHERE md.movie_id=m.id AND md.director_id=ANY($3)))
 GROUP BY g.id ORDER BY g.name_ru`
	ids := f.DirectorIDs
	if ids == nil {
		ids = []int64{}
	}
	rows, err := r.tx.Querier(ctx).Query(ctx, q, f.UserID, f.MediaType, ids)
	if err != nil {
		return nil, fmt.Errorf("collection genres: %w", err)
	}
	defer rows.Close()
	out := make([]movie.GenreStats, 0)
	for rows.Next() {
		var g movie.GenreStats
		if err := rows.Scan(&g.ID, &g.TMDBID, &g.NameRU, &g.NameEN, &g.WantToWatchCount, &g.WatchedCount); err != nil {
			return nil, err
		}
		out = append(out, g)
	}
	return out, rows.Err()
}

// Statistics reads all counters in a single database snapshot. No catalogue join
// is needed: each user_movies row represents one film or one complete series.
func (r *MovieRepository) Statistics(ctx context.Context, userID int64) (movie.Statistics, error) {
	ctx = queryName(ctx, "movie.statistics")

	const query = `SELECT count(*),
 count(*) FILTER (WHERE status='want_to_watch'),
 count(*) FILTER (WHERE status='watched'),
 (SELECT count(*) FROM tags WHERE user_id=$1)
 FROM user_movies WHERE user_id=$1`
	var stats movie.Statistics
	if err := r.tx.Querier(ctx).QueryRow(ctx, query, userID).Scan(&stats.TotalCount, &stats.WantToWatchCount, &stats.WatchedCount, &stats.TagCount); err != nil {
		return movie.Statistics{}, fmt.Errorf("collection statistics: %w", err)
	}
	return stats, nil
}
