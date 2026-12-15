// Package tags — личные теги пользователя: CRUD и набор тегов записи
// коллекции.
package tags

import (
	"context"
	"fmt"

	"github.com/arrowwhi/kinolist/internal/domain/movie"
	"github.com/arrowwhi/kinolist/internal/domain/tag"
)

//go:generate mockgen -source=usecase.go -destination=mocks/mocks.go -package=mocks

// Интерфейсы объявлены здесь, на стороне потребителя.
type (
	tagRepository interface {
		List(ctx context.Context, userID int64) ([]tag.Tag, error)
		Get(ctx context.Context, userID, id int64) (tag.Tag, error)
		Create(ctx context.Context, t tag.Tag) (tag.Tag, error)
		Update(ctx context.Context, userID, id int64, upd tag.Update) (tag.Tag, error)
		Delete(ctx context.Context, userID, id int64) error
		Count(ctx context.Context, userID int64) (int, error)
		CountOwned(ctx context.Context, userID int64, ids []int64) (int, error)
		ReplaceForUserMovie(ctx context.Context, userMovieID int64, tagIDs []int64) error
	}

	// movieReader — блокировка и карточка записи коллекции вместе с тегами.
	movieReader interface {
		LockUserMovie(ctx context.Context, userID, userMovieID int64) error
		Get(ctx context.Context, userID, userMovieID int64) (movie.UserMovie, error)
	}

	txManager interface {
		BeginTransaction(ctx context.Context) (context.Context, error)
		FinishTransaction(ctx context.Context, err *error)
	}
)

type Deps struct {
	Tags   tagRepository
	Movies movieReader
	Tx     txManager
}

type UseCase struct {
	tags   tagRepository
	movies movieReader
	tx     txManager
}

func New(d Deps) *UseCase {
	return &UseCase{tags: d.Tags, movies: d.Movies, tx: d.Tx}
}

func (uc *UseCase) List(ctx context.Context, userID int64) ([]tag.Tag, error) {
	items, err := uc.tags.List(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("list tags: %w", err)
	}
	return items, nil
}

func (uc *UseCase) Get(ctx context.Context, userID, id int64) (tag.Tag, error) {
	if id <= 0 {
		return tag.Tag{}, tag.ErrNotFound
	}
	t, err := uc.tags.Get(ctx, userID, id)
	if err != nil {
		return tag.Tag{}, fmt.Errorf("get tag: %w", err)
	}
	return t, nil
}

// Create заводит тег. Лимит проверяется без блокировок: гонка двух
// одновременных запросов на 101-й тег допустима.
func (uc *UseCase) Create(ctx context.Context, userID int64, name, emoji string, isFavorite bool) (tag.Tag, error) {
	name, err := tag.NormalizeName(name)
	if err != nil {
		return tag.Tag{}, err
	}
	emoji, err = tag.NormalizeEmoji(emoji)
	if err != nil {
		return tag.Tag{}, err
	}
	n, err := uc.tags.Count(ctx, userID)
	if err != nil {
		return tag.Tag{}, fmt.Errorf("count tags: %w", err)
	}
	if n >= tag.MaxPerUser {
		return tag.Tag{}, tag.ErrLimitReached
	}
	t, err := uc.tags.Create(ctx, tag.Tag{UserID: userID, Name: name, Emoji: emoji, IsFavorite: isFavorite})
	if err != nil {
		return tag.Tag{}, fmt.Errorf("create tag: %w", err)
	}
	return t, nil
}

func (uc *UseCase) Update(ctx context.Context, userID, id int64, upd tag.Update) (tag.Tag, error) {
	upd, err := upd.Normalize()
	if err != nil {
		return tag.Tag{}, err
	}
	if id <= 0 {
		return tag.Tag{}, tag.ErrNotFound
	}
	t, err := uc.tags.Update(ctx, userID, id, upd)
	if err != nil {
		return tag.Tag{}, fmt.Errorf("update tag: %w", err)
	}
	return t, nil
}

func (uc *UseCase) Delete(ctx context.Context, userID, id int64) error {
	if id <= 0 {
		return tag.ErrNotFound
	}
	if err := uc.tags.Delete(ctx, userID, id); err != nil {
		return fmt.Errorf("delete tag: %w", err)
	}
	return nil
}

// SetMovieTags заменяет набор тегов записи коллекции целиком в одной
// транзакции и возвращает обновлённую карточку. Запись блокируется первым
// действием: иначе две параллельные замены под READ COMMITTED могли бы
// оставить объединение наборов.
func (uc *UseCase) SetMovieTags(ctx context.Context, userID, userMovieID int64, tagIDs []int64) (_ movie.UserMovie, err error) {
	ctx, err = uc.tx.BeginTransaction(ctx)
	if err != nil {
		return movie.UserMovie{}, fmt.Errorf("begin transaction: %w", err)
	}
	defer uc.tx.FinishTransaction(ctx, &err)

	if err = uc.movies.LockUserMovie(ctx, userID, userMovieID); err != nil {
		return movie.UserMovie{}, fmt.Errorf("lock user movie: %w", err)
	}
	var ids []int64
	if ids, err = uniqueIDs(tagIDs); err != nil {
		return movie.UserMovie{}, err
	}
	if len(ids) > 0 {
		var owned int
		if owned, err = uc.tags.CountOwned(ctx, userID, ids); err != nil {
			return movie.UserMovie{}, fmt.Errorf("count owned tags: %w", err)
		}
		if owned != len(ids) {
			err = tag.ErrUnknownTag
			return movie.UserMovie{}, err
		}
	}
	if err = uc.tags.ReplaceForUserMovie(ctx, userMovieID, ids); err != nil {
		return movie.UserMovie{}, fmt.Errorf("replace movie tags: %w", err)
	}
	um, err := uc.movies.Get(ctx, userID, userMovieID)
	if err != nil {
		return movie.UserMovie{}, fmt.Errorf("get user movie: %w", err)
	}
	return um, nil
}

// uniqueIDs схлопывает дубли, сохраняя порядок. Любой id ≤ 0 заведомо не
// принадлежит пользователю; больше MaxPerUser уникальных id — тоже: столько
// тегов у пользователя быть не может.
func uniqueIDs(ids []int64) ([]int64, error) {
	seen := make(map[int64]struct{}, len(ids))
	out := make([]int64, 0, len(ids))
	for _, id := range ids {
		if id <= 0 {
			return nil, tag.ErrUnknownTag
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	if len(out) > tag.MaxPerUser {
		return nil, tag.ErrUnknownTag
	}
	return out, nil
}
