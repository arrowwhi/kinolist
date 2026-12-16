package postgres

import (
	"context"
	"fmt"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"

	"github.com/arrowwhi/kinolist/internal/domain/tag"
	"github.com/arrowwhi/kinolist/pkg/transactions"
)

// TagRepository хранит личные теги пользователей и их связи с записями
// коллекции. Каждый запрос ограничен user_id владельца.
type TagRepository struct {
	tx *transactions.Manager
}

func NewTagRepository(tx *transactions.Manager) *TagRepository {
	return &TagRepository{tx: tx}
}

// tagCountsSelect — тег со счётчиками записей коллекции по статусам.
// Порядок ORDER BY tagOrder — общий для списка тегов и тегов карточки.
const (
	tagCountsSelect = `
		SELECT t.id, t.user_id, t.name, t.emoji, t.is_favorite,
		       count(um.id) FILTER (WHERE um.status = 'want_to_watch'),
		       count(um.id) FILTER (WHERE um.status = 'watched'),
		       t.created_at, t.updated_at
		FROM tags t
		LEFT JOIN user_movie_tags umt ON umt.tag_id = t.id
		LEFT JOIN user_movies um ON um.id = umt.user_movie_id`
	tagCountsGroup = `
		GROUP BY t.id
		ORDER BY t.is_favorite DESC,
		         count(um.id) FILTER (WHERE um.status IN ('want_to_watch', 'watched')) DESC,
		         t.name_key, t.id`
)

func scanTag(row scanner) (tag.Tag, error) {
	var t tag.Tag
	err := row.Scan(&t.ID, &t.UserID, &t.Name, &t.Emoji, &t.IsFavorite,
		&t.WantToWatchCount, &t.WatchedCount, &t.CreatedAt, &t.UpdatedAt)
	return t, err
}

// List отдаёт все теги пользователя со счётчиками в порядке контракта:
// избранные, затем по числу фильмов, затем по названию.
func (r *TagRepository) List(ctx context.Context, userID int64) ([]tag.Tag, error) {
	ctx = queryName(ctx, "tag.list")

	rows, err := r.tx.Querier(ctx).Query(ctx, tagCountsSelect+` WHERE t.user_id = $1`+tagCountsGroup, userID)
	if err != nil {
		return nil, fmt.Errorf("list tags: %w", err)
	}
	defer rows.Close()

	out, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (tag.Tag, error) {
		return scanTag(row)
	})
	if err != nil {
		return nil, fmt.Errorf("scan tags: %w", err)
	}
	return out, nil
}

func (r *TagRepository) Get(ctx context.Context, userID, id int64) (tag.Tag, error) {
	ctx = queryName(ctx, "tag.get")

	t, err := scanTag(r.tx.Querier(ctx).QueryRow(ctx,
		tagCountsSelect+` WHERE t.user_id = $1 AND t.id = $2`+tagCountsGroup, userID, id))
	if err != nil {
		if isNoRows(err) {
			return tag.Tag{}, tag.ErrNotFound
		}
		return tag.Tag{}, fmt.Errorf("get tag: %w", err)
	}
	return t, nil
}

// Create вставляет тег одиночным запросом: перехват 23505 внутри
// транзакции перевёл бы её в aborted. Счётчики нового тега нулевые.
func (r *TagRepository) Create(ctx context.Context, t tag.Tag) (tag.Tag, error) {
	ctx = queryName(ctx, "tag.create")

	sql, args, err := builder.Insert("tags").
		Columns("user_id", "name", "name_key", "emoji", "is_favorite").
		Values(t.UserID, t.Name, tag.NameKey(t.Name), t.Emoji, t.IsFavorite).
		Suffix("RETURNING id, created_at, updated_at").
		ToSql()
	if err != nil {
		return tag.Tag{}, fmt.Errorf("build create tag: %w", err)
	}

	if err := r.tx.Querier(ctx).QueryRow(ctx, sql, args...).Scan(&t.ID, &t.CreatedAt, &t.UpdatedAt); err != nil {
		if isTagNameConflict(err) {
			return tag.Tag{}, tag.ErrAlreadyExists
		}
		return tag.Tag{}, fmt.Errorf("create tag: %w", err)
	}
	t.WantToWatchCount, t.WatchedCount = 0, 0
	return t, nil
}

// Update меняет переданные поля и возвращает тег с актуальными счётчиками.
func (r *TagRepository) Update(ctx context.Context, userID, id int64, upd tag.Update) (tag.Tag, error) {
	ctx = queryName(ctx, "tag.update")

	q := builder.Update("tags").
		Set("updated_at", squirrel.Expr("now()")).
		Where(squirrel.Eq{"user_id": userID, "id": id})
	if upd.Name != nil {
		q = q.Set("name", *upd.Name).Set("name_key", tag.NameKey(*upd.Name))
	}
	if upd.Emoji != nil {
		q = q.Set("emoji", *upd.Emoji)
	}
	if upd.IsFavorite != nil {
		q = q.Set("is_favorite", *upd.IsFavorite)
	}

	sql, args, err := q.Suffix("RETURNING id").ToSql()
	if err != nil {
		return tag.Tag{}, fmt.Errorf("build update tag: %w", err)
	}

	var updated int64
	if err := r.tx.Querier(ctx).QueryRow(ctx, sql, args...).Scan(&updated); err != nil {
		if isNoRows(err) {
			return tag.Tag{}, tag.ErrNotFound
		}
		if isTagNameConflict(err) {
			return tag.Tag{}, tag.ErrAlreadyExists
		}
		return tag.Tag{}, fmt.Errorf("update tag: %w", err)
	}

	return r.Get(ctx, userID, id)
}

// Delete удаляет тег; связи с записями коллекции уходят каскадом.
func (r *TagRepository) Delete(ctx context.Context, userID, id int64) error {
	ctx = queryName(ctx, "tag.delete")

	res, err := r.tx.Querier(ctx).Exec(ctx, `DELETE FROM tags WHERE user_id = $1 AND id = $2`, userID, id)
	if err != nil {
		return fmt.Errorf("delete tag: %w", err)
	}
	if res.RowsAffected() == 0 {
		return tag.ErrNotFound
	}
	return nil
}

// Count — число тегов пользователя.
func (r *TagRepository) Count(ctx context.Context, userID int64) (int, error) {
	ctx = queryName(ctx, "tag.count")

	var n int
	if err := r.tx.Querier(ctx).QueryRow(ctx, `SELECT count(*) FROM tags WHERE user_id = $1`, userID).Scan(&n); err != nil {
		return 0, fmt.Errorf("count tags: %w", err)
	}
	return n, nil
}

// CountOwned — сколько из переданных id принадлежат пользователю.
// id должны быть уникальными: дубли считаются один раз.
func (r *TagRepository) CountOwned(ctx context.Context, userID int64, ids []int64) (int, error) {
	ctx = queryName(ctx, "tag.count_owned")

	if len(ids) == 0 {
		return 0, nil
	}
	var n int
	if err := r.tx.Querier(ctx).
		QueryRow(ctx, `SELECT count(*) FROM tags WHERE user_id = $1 AND id = ANY($2)`, userID, ids).
		Scan(&n); err != nil {
		return 0, fmt.Errorf("count owned tags: %w", err)
	}
	return n, nil
}

// ReplaceForUserMovie заменяет набор тегов записи коллекции целиком.
// Владение записью и тегами проверяет вызывающий usecase в той же
// транзакции.
func (r *TagRepository) ReplaceForUserMovie(ctx context.Context, userMovieID int64, tagIDs []int64) error {
	ctx = queryName(ctx, "tag.replace_for_user_movie")

	q := r.tx.Querier(ctx)
	if _, err := q.Exec(ctx, `DELETE FROM user_movie_tags WHERE user_movie_id = $1`, userMovieID); err != nil {
		return fmt.Errorf("clear user movie tags: %w", err)
	}
	if len(tagIDs) == 0 {
		return nil
	}
	const insert = `
		INSERT INTO user_movie_tags (user_movie_id, tag_id)
		SELECT $1, unnest($2::bigint[])
		ON CONFLICT DO NOTHING`
	if _, err := q.Exec(ctx, insert, userMovieID, tagIDs); err != nil {
		// Тег удалили между проверкой владения и вставкой.
		if hasCode(err, codeForeignKeyViolation) {
			return tag.ErrUnknownTag
		}
		return fmt.Errorf("insert user movie tags: %w", err)
	}
	return nil
}
