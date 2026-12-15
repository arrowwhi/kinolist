package tags_test

import (
	"context"
	"errors"
	"testing"

	"go.uber.org/mock/gomock"

	"github.com/arrowwhi/kinolist/internal/domain/movie"
	"github.com/arrowwhi/kinolist/internal/domain/tag"
	"github.com/arrowwhi/kinolist/internal/usecase/tags"
	"github.com/arrowwhi/kinolist/internal/usecase/tags/mocks"
)

type env struct {
	uc     *tags.UseCase
	repo   *mocks.MocktagRepository
	movies *mocks.MockmovieReader
	tx     *mocks.MocktxManager
	// finished — ошибка, с которой закрыта транзакция (nil — commit).
	finished *error
}

func newEnv(t *testing.T) *env {
	t.Helper()
	ctrl := gomock.NewController(t)
	e := &env{
		repo:   mocks.NewMocktagRepository(ctrl),
		movies: mocks.NewMockmovieReader(ctrl),
		tx:     mocks.NewMocktxManager(ctrl),
	}
	e.uc = tags.New(tags.Deps{Tags: e.repo, Movies: e.movies, Tx: e.tx})
	return e
}

// expectTx ожидает одну транзакцию и запоминает, с какой ошибкой она закрыта.
func (e *env) expectTx() {
	e.tx.EXPECT().BeginTransaction(gomock.Any()).DoAndReturn(func(ctx context.Context) (context.Context, error) { return ctx, nil })
	e.tx.EXPECT().FinishTransaction(gomock.Any(), gomock.Any()).Do(func(_ context.Context, err *error) {
		v := *err
		e.finished = &v
	})
}

func (e *env) assertRolledBack(t *testing.T) {
	t.Helper()
	if e.finished == nil || *e.finished == nil {
		t.Fatalf("транзакция не откатилась: %v", e.finished)
	}
}

func TestCreateNormalizesAndDefaultsEmoji(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	e.repo.EXPECT().Count(ctx, int64(1)).Return(3, nil)
	e.repo.EXPECT().Create(ctx, tag.Tag{UserID: 1, Name: "Новогоднее", Emoji: tag.DefaultEmoji, IsFavorite: true}).
		Return(tag.Tag{ID: 7, UserID: 1, Name: "Новогоднее", Emoji: tag.DefaultEmoji, IsFavorite: true}, nil)

	got, err := e.uc.Create(ctx, 1, "  Новогоднее ", " ", true)
	if err != nil || got.ID != 7 {
		t.Fatalf("got %+v %v", got, err)
	}
}

func TestCreateValidation(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	if _, err := e.uc.Create(ctx, 1, "   ", "", false); !errors.Is(err, tag.ErrInvalidName) {
		t.Fatalf("name: %v", err)
	}
	if _, err := e.uc.Create(ctx, 1, "Кино", "abc", false); !errors.Is(err, tag.ErrInvalidEmoji) {
		t.Fatalf("emoji: %v", err)
	}
}

func TestCreateLimitReached(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	e.repo.EXPECT().Count(ctx, int64(1)).Return(tag.MaxPerUser, nil)

	if _, err := e.uc.Create(ctx, 1, "Ещё один", "🎬", false); !errors.Is(err, tag.ErrLimitReached) {
		t.Fatalf("err = %v", err)
	}
}

func TestCreateDuplicate(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	e.repo.EXPECT().Count(ctx, int64(1)).Return(99, nil)
	e.repo.EXPECT().Create(ctx, gomock.Any()).Return(tag.Tag{}, tag.ErrAlreadyExists)

	if _, err := e.uc.Create(ctx, 1, "Кино", "", false); !errors.Is(err, tag.ErrAlreadyExists) {
		t.Fatalf("err = %v", err)
	}
}

func TestUpdate(t *testing.T) {
	ctx := context.Background()

	t.Run("пустое изменение", func(t *testing.T) {
		e := newEnv(t)
		if _, err := e.uc.Update(ctx, 1, 5, tag.Update{}); !errors.Is(err, tag.ErrEmptyUpdate) {
			t.Fatalf("err = %v", err)
		}
	})
	t.Run("невалидное название", func(t *testing.T) {
		e := newEnv(t)
		name := ""
		if _, err := e.uc.Update(ctx, 1, 5, tag.Update{Name: &name}); !errors.Is(err, tag.ErrInvalidName) {
			t.Fatalf("err = %v", err)
		}
	})
	t.Run("пустой эмодзи становится дефолтным", func(t *testing.T) {
		e := newEnv(t)
		emoji, name := "", " Летнее "
		e.repo.EXPECT().Update(ctx, int64(1), int64(5), gomock.Any()).
			DoAndReturn(func(_ context.Context, _, _ int64, upd tag.Update) (tag.Tag, error) {
				if *upd.Emoji != tag.DefaultEmoji || *upd.Name != "Летнее" || upd.IsFavorite != nil {
					t.Fatalf("upd: %+v", upd)
				}
				return tag.Tag{ID: 5, WatchedCount: 2}, nil
			})
		got, err := e.uc.Update(ctx, 1, 5, tag.Update{Name: &name, Emoji: &emoji})
		if err != nil || got.WatchedCount != 2 {
			t.Fatalf("got %+v %v", got, err)
		}
	})
	t.Run("чужой тег", func(t *testing.T) {
		e := newEnv(t)
		fav := true
		e.repo.EXPECT().Update(ctx, int64(1), int64(5), gomock.Any()).Return(tag.Tag{}, tag.ErrNotFound)
		if _, err := e.uc.Update(ctx, 1, 5, tag.Update{IsFavorite: &fav}); !errors.Is(err, tag.ErrNotFound) {
			t.Fatalf("err = %v", err)
		}
	})
}

func TestGetAndDeleteRejectNonPositiveID(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	if _, err := e.uc.Get(ctx, 1, 0); !errors.Is(err, tag.ErrNotFound) {
		t.Fatalf("get: %v", err)
	}
	if err := e.uc.Delete(ctx, 1, -1); !errors.Is(err, tag.ErrNotFound) {
		t.Fatalf("delete: %v", err)
	}
	e.repo.EXPECT().Delete(ctx, int64(1), int64(3)).Return(tag.ErrNotFound)
	if err := e.uc.Delete(ctx, 1, 3); !errors.Is(err, tag.ErrNotFound) {
		t.Fatalf("delete foreign: %v", err)
	}
}

func TestSetMovieTagsDeduplicates(t *testing.T) {
	e := newEnv(t)
	e.expectTx()
	ctx := context.Background()
	want := movie.UserMovie{ID: 10, Tags: []tag.Tag{{ID: 12}, {ID: 3}}}
	gomock.InOrder(
		e.movies.EXPECT().LockUserMovie(gomock.Any(), int64(1), int64(10)).Return(nil),
		e.repo.EXPECT().CountOwned(gomock.Any(), int64(1), []int64{3, 12}).Return(2, nil),
		e.repo.EXPECT().ReplaceForUserMovie(gomock.Any(), int64(10), []int64{3, 12}).Return(nil),
		e.movies.EXPECT().Get(gomock.Any(), int64(1), int64(10)).Return(want, nil),
	)

	got, err := e.uc.SetMovieTags(ctx, 1, 10, []int64{3, 12, 3, 12})
	if err != nil || len(got.Tags) != 2 {
		t.Fatalf("got %+v %v", got, err)
	}
	if e.finished == nil || *e.finished != nil {
		t.Fatalf("транзакция должна закоммититься: %v", e.finished)
	}
}

func TestSetMovieTagsEmptySetClearsAll(t *testing.T) {
	e := newEnv(t)
	e.expectTx()
	ctx := context.Background()
	e.movies.EXPECT().LockUserMovie(gomock.Any(), int64(1), int64(10)).Return(nil)
	e.movies.EXPECT().Get(gomock.Any(), int64(1), int64(10)).Return(movie.UserMovie{ID: 10}, nil)
	e.repo.EXPECT().ReplaceForUserMovie(gomock.Any(), int64(10), []int64{}).Return(nil)

	if _, err := e.uc.SetMovieTags(ctx, 1, 10, []int64{}); err != nil {
		t.Fatal(err)
	}
}

func TestSetMovieTagsForeignMovie(t *testing.T) {
	e := newEnv(t)
	e.expectTx()
	e.movies.EXPECT().LockUserMovie(gomock.Any(), int64(1), int64(10)).Return(movie.ErrNotFound)

	if _, err := e.uc.SetMovieTags(context.Background(), 1, 10, []int64{3}); !errors.Is(err, movie.ErrNotFound) {
		t.Fatalf("err = %v", err)
	}
	e.assertRolledBack(t)
}

func TestSetMovieTagsNonPositiveID(t *testing.T) {
	e := newEnv(t)
	e.expectTx()
	e.movies.EXPECT().LockUserMovie(gomock.Any(), int64(1), int64(10)).Return(nil)

	if _, err := e.uc.SetMovieTags(context.Background(), 1, 10, []int64{3, 0}); !errors.Is(err, tag.ErrUnknownTag) {
		t.Fatalf("err = %v", err)
	}
	e.assertRolledBack(t)
}

func TestSetMovieTagsForeignTag(t *testing.T) {
	e := newEnv(t)
	e.expectTx()
	e.movies.EXPECT().LockUserMovie(gomock.Any(), int64(1), int64(10)).Return(nil)
	e.repo.EXPECT().CountOwned(gomock.Any(), int64(1), []int64{3, 99}).Return(1, nil)

	if _, err := e.uc.SetMovieTags(context.Background(), 1, 10, []int64{3, 99}); !errors.Is(err, tag.ErrUnknownTag) {
		t.Fatalf("err = %v", err)
	}
	e.assertRolledBack(t)
}

func TestSetMovieTagsRollsBackOnReplaceError(t *testing.T) {
	e := newEnv(t)
	e.expectTx()
	boom := errors.New("boom")
	e.movies.EXPECT().LockUserMovie(gomock.Any(), int64(1), int64(10)).Return(nil)
	e.repo.EXPECT().CountOwned(gomock.Any(), int64(1), []int64{3}).Return(1, nil)
	e.repo.EXPECT().ReplaceForUserMovie(gomock.Any(), int64(10), []int64{3}).Return(boom)

	if _, err := e.uc.SetMovieTags(context.Background(), 1, 10, []int64{3}); !errors.Is(err, boom) {
		t.Fatalf("err = %v", err)
	}
	e.assertRolledBack(t)
}

func TestSetMovieTagsTooManyIDsSkipsDatabase(t *testing.T) {
	e := newEnv(t)
	e.expectTx()
	e.movies.EXPECT().LockUserMovie(gomock.Any(), int64(1), int64(10)).Return(nil)
	ids := make([]int64, 0, tag.MaxPerUser+2)
	for i := int64(1); i <= tag.MaxPerUser+1; i++ {
		ids = append(ids, i)
	}
	ids = append(ids, 1) // дубль не считается

	if _, err := e.uc.SetMovieTags(context.Background(), 1, 10, ids); !errors.Is(err, tag.ErrUnknownTag) {
		t.Fatalf("err = %v", err)
	}
	e.assertRolledBack(t)
}

func TestSetMovieTagsExactlyMaxIDsAllowed(t *testing.T) {
	e := newEnv(t)
	e.expectTx()
	ids := make([]int64, 0, tag.MaxPerUser+1)
	for i := int64(1); i <= tag.MaxPerUser; i++ {
		ids = append(ids, i)
	}
	ids = append(ids, 1) // дубль схлопывается, уникальных ровно MaxPerUser
	e.movies.EXPECT().LockUserMovie(gomock.Any(), int64(1), int64(10)).Return(nil)
	e.repo.EXPECT().CountOwned(gomock.Any(), int64(1), ids[:tag.MaxPerUser]).Return(tag.MaxPerUser, nil)
	e.repo.EXPECT().ReplaceForUserMovie(gomock.Any(), int64(10), ids[:tag.MaxPerUser]).Return(nil)
	e.movies.EXPECT().Get(gomock.Any(), int64(1), int64(10)).Return(movie.UserMovie{ID: 10}, nil)

	if _, err := e.uc.SetMovieTags(context.Background(), 1, 10, ids); err != nil {
		t.Fatal(err)
	}
}
