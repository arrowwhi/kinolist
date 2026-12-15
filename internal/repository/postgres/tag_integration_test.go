//go:build integration

package postgres_test

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/arrowwhi/kinolist/internal/domain/movie"
	"github.com/arrowwhi/kinolist/internal/domain/tag"
	"github.com/arrowwhi/kinolist/internal/repository/postgres"
)

type tagEnv struct {
	t      *testing.T
	ctx    context.Context
	tags   *postgres.TagRepository
	movies *postgres.MovieRepository
}

func newTagEnv(t *testing.T) tagEnv {
	t.Helper()
	truncate(t)
	m := newManager(t)
	return tagEnv{t: t, ctx: context.Background(), tags: postgres.NewTagRepository(m), movies: postgres.NewMovieRepository(m)}
}

func (e tagEnv) create(userID int64, name string, favorite bool) tag.Tag {
	e.t.Helper()
	got, err := e.tags.Create(e.ctx, tag.Tag{UserID: userID, Name: name, Emoji: "🎄", IsFavorite: favorite})
	if err != nil {
		e.t.Fatalf("create %q: %v", name, err)
	}
	return got
}

func (e tagEnv) entry(userID int64, tmdbID int32, mt movie.MediaType, status movie.Status) movie.UserMovie {
	e.t.Helper()
	m, err := e.movies.Upsert(e.ctx, movie.Movie{TMDBID: tmdbID, Title: "Work", MediaType: mt})
	if err != nil {
		e.t.Fatal(err)
	}
	um, err := e.movies.Add(e.ctx, movie.UserMovie{UserID: userID, Movie: m, Status: status})
	if err != nil {
		e.t.Fatal(err)
	}
	return um
}

func (e tagEnv) setTags(userMovieID int64, ids ...int64) {
	e.t.Helper()
	if ids == nil {
		ids = []int64{}
	}
	if err := e.tags.ReplaceForUserMovie(e.ctx, userMovieID, ids); err != nil {
		e.t.Fatal(err)
	}
}

func tagIDs(tags []tag.Tag) []int64 {
	out := make([]int64, 0, len(tags))
	for _, t := range tags {
		out = append(out, t.ID)
	}
	return out
}

func equalIDs(a, b []int64) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestTagsCRUDAndCaseInsensitiveUniqueness(t *testing.T) {
	e := newTagEnv(t)
	u, other := seedUser(t, 9801), seedUser(t, 9802)

	created := e.create(u.ID, "Новогоднее", true)
	if created.ID == 0 || created.CreatedAt.IsZero() || created.WatchedCount != 0 || created.WantToWatchCount != 0 {
		t.Fatalf("created: %+v", created)
	}
	for _, dup := range []string{"НОВОГОДНЕЕ", "новогоднее"} {
		if _, err := e.tags.Create(e.ctx, tag.Tag{UserID: u.ID, Name: dup, Emoji: "🎄"}); !errors.Is(err, tag.ErrAlreadyExists) {
			t.Fatalf("duplicate %q: %v", dup, err)
		}
	}
	// У другого пользователя то же название допустимо.
	foreign := e.create(other.ID, "Новогоднее", false)

	got, err := e.tags.Get(e.ctx, u.ID, created.ID)
	if err != nil || got.Name != "Новогоднее" || got.Emoji != "🎄" || !got.IsFavorite {
		t.Fatalf("get: %+v %v", got, err)
	}
	if _, err := e.tags.Get(e.ctx, u.ID, foreign.ID); !errors.Is(err, tag.ErrNotFound) {
		t.Fatalf("foreign get: %v", err)
	}

	// Переименование в своё же имя с другим регистром разрешено.
	name := "НОВОГОДНЕЕ"
	renamed, err := e.tags.Update(e.ctx, u.ID, created.ID, tag.Update{Name: &name})
	if err != nil || renamed.Name != "НОВОГОДНЕЕ" || renamed.UpdatedAt.Before(created.UpdatedAt) {
		t.Fatalf("rename same key: %+v %v", renamed, err)
	}
	second := e.create(u.ID, "Летнее", false)
	clash := "новогоднее"
	if _, err := e.tags.Update(e.ctx, u.ID, second.ID, tag.Update{Name: &clash}); !errors.Is(err, tag.ErrAlreadyExists) {
		t.Fatalf("rename clash: %v", err)
	}
	emoji, fav := "☀️", true
	upd, err := e.tags.Update(e.ctx, u.ID, second.ID, tag.Update{Emoji: &emoji, IsFavorite: &fav})
	if err != nil || upd.Emoji != "☀️" || !upd.IsFavorite || upd.Name != "Летнее" {
		t.Fatalf("update: %+v %v", upd, err)
	}
	if _, err := e.tags.Update(e.ctx, u.ID, foreign.ID, tag.Update{IsFavorite: &fav}); !errors.Is(err, tag.ErrNotFound) {
		t.Fatalf("foreign update: %v", err)
	}

	n, err := e.tags.Count(e.ctx, u.ID)
	if err != nil || n != 2 {
		t.Fatalf("count: %d %v", n, err)
	}
	owned, err := e.tags.CountOwned(e.ctx, u.ID, []int64{created.ID, second.ID, foreign.ID})
	if err != nil || owned != 2 {
		t.Fatalf("count owned: %d %v", owned, err)
	}

	if err := e.tags.Delete(e.ctx, u.ID, foreign.ID); !errors.Is(err, tag.ErrNotFound) {
		t.Fatalf("foreign delete: %v", err)
	}
	if err := e.tags.Delete(e.ctx, u.ID, second.ID); err != nil {
		t.Fatal(err)
	}
	if err := e.tags.Delete(e.ctx, u.ID, second.ID); !errors.Is(err, tag.ErrNotFound) {
		t.Fatalf("repeat delete: %v", err)
	}
	stats, err := e.movies.Statistics(e.ctx, u.ID)
	if err != nil || stats.TagCount != 1 {
		t.Fatalf("statistics tag_count: %+v %v", stats, err)
	}
}

func TestTagsOrderCountersAndCascades(t *testing.T) {
	e := newTagEnv(t)
	u, other := seedUser(t, 9811), seedUser(t, 9812)

	film := e.entry(u.ID, 1, movie.MediaMovie, movie.StatusWatched)
	series := e.entry(u.ID, 1, movie.MediaTV, movie.StatusWantToWatch)
	third := e.entry(u.ID, 2, movie.MediaMovie, movie.StatusWantToWatch)
	e.entry(other.ID, 1, movie.MediaMovie, movie.StatusWatched)

	b := e.create(u.ID, "Бэ", false)
	a := e.create(u.ID, "а", false) // по name_key «а» < «бэ», хотя по name «Б» < «а»
	popular := e.create(u.ID, "Ё-популярный", false)
	fav := e.create(u.ID, "Я-избранное", true)

	e.setTags(film.ID, b.ID, popular.ID, a.ID)
	e.setTags(series.ID, popular.ID)
	e.setTags(third.ID, popular.ID, fav.ID)

	list, err := e.tags.List(e.ctx, u.ID)
	if err != nil {
		t.Fatal(err)
	}
	// избранное → число фильмов → название без учёта регистра.
	if want := []int64{fav.ID, popular.ID, a.ID, b.ID}; !equalIDs(tagIDs(list), want) {
		t.Fatalf("order: %+v, want %v", list, want)
	}
	if p := list[1]; p.WatchedCount != 1 || p.WantToWatchCount != 2 {
		t.Fatalf("counters: %+v", p)
	}
	if got, _ := e.tags.Get(e.ctx, u.ID, b.ID); got.WatchedCount != 1 || got.WantToWatchCount != 0 {
		t.Fatalf("get counters: %+v", got)
	}

	card, err := e.movies.Get(e.ctx, u.ID, third.ID)
	if err != nil || !equalIDs(tagIDs(card.Tags), []int64{fav.ID, popular.ID}) || card.Tags[0].Name != "Я-избранное" || !card.Tags[0].IsFavorite {
		t.Fatalf("card tags: %+v %v", card.Tags, err)
	}
	items, err := e.movies.List(e.ctx, movie.Filter{UserID: u.ID, SortBy: movie.SortByAddedAt})
	if err != nil || len(items) != 3 {
		t.Fatalf("list: %+v %v", items, err)
	}
	for _, it := range items {
		if it.ID == film.ID && !equalIDs(tagIDs(it.Tags), []int64{popular.ID, a.ID, b.ID}) {
			t.Fatalf("film tags: %+v", it.Tags)
		}
	}

	// Повторная замена переписывает набор, пустой набор снимает всё.
	e.setTags(film.ID, b.ID)
	if card, _ := e.movies.Get(e.ctx, u.ID, film.ID); !equalIDs(tagIDs(card.Tags), []int64{b.ID}) {
		t.Fatalf("replace: %+v", card.Tags)
	}
	e.setTags(film.ID)
	if card, _ := e.movies.Get(e.ctx, u.ID, film.ID); card.Tags != nil {
		t.Fatalf("clear: %+v", card.Tags)
	}

	// Удаление тега снимает связи, записи коллекции остаются.
	if err := e.tags.Delete(e.ctx, u.ID, fav.ID); err != nil {
		t.Fatal(err)
	}
	card, err = e.movies.Get(e.ctx, u.ID, third.ID)
	if err != nil || !equalIDs(tagIDs(card.Tags), []int64{popular.ID}) {
		t.Fatalf("after tag delete: %+v %v", card.Tags, err)
	}
	// Удаление записи коллекции снимает её связи, тег остаётся.
	if err := e.movies.Delete(e.ctx, u.ID, third.ID); err != nil {
		t.Fatal(err)
	}
	p, err := e.tags.Get(e.ctx, u.ID, popular.ID)
	if err != nil || p.WantToWatchCount != 1 || p.WatchedCount != 0 {
		t.Fatalf("after entry delete: %+v %v", p, err)
	}
}

func TestTagFilterOrWithoutDuplicates(t *testing.T) {
	e := newTagEnv(t)
	u, other := seedUser(t, 9821), seedUser(t, 9822)

	film := e.entry(u.ID, 1, movie.MediaMovie, movie.StatusWatched)
	series := e.entry(u.ID, 1, movie.MediaTV, movie.StatusWantToWatch)
	untagged := e.entry(u.ID, 2, movie.MediaMovie, movie.StatusWatched)
	foreignEntry := e.entry(other.ID, 3, movie.MediaMovie, movie.StatusWatched)
	rating := int16(8)
	if _, err := e.movies.Update(e.ctx, u.ID, film.ID, movie.Update{UserRating: &rating}); err != nil {
		t.Fatal(err)
	}

	x := e.create(u.ID, "Икс", false)
	y := e.create(u.ID, "Игрек", false)
	foreignTag := e.create(other.ID, "Чужой", false)
	e.setTags(film.ID, x.ID, y.ID)
	e.setTags(series.ID, y.ID)
	e.setTags(foreignEntry.ID, foreignTag.ID)
	_ = untagged

	f := movie.Filter{UserID: u.ID, TagIDs: []int64{x.ID, y.ID}}
	items, err := e.movies.List(e.ctx, f)
	if err != nil || len(items) != 2 {
		t.Fatalf("list OR: %+v %v", items, err)
	}
	count, err := e.movies.Count(e.ctx, f)
	if err != nil || count != 2 {
		t.Fatalf("OR must not duplicate entries: %d %v", count, err)
	}
	f.Query = "no matching movie"
	summary, err := e.movies.Summary(e.ctx, f)
	if err != nil || summary.MovieCount != 2 || summary.RatedCount != 1 || summary.AverageUserRating == nil || *summary.AverageUserRating != 8 {
		t.Fatalf("summary: %+v %v", summary, err)
	}

	// AND со статусом и типом.
	watched := movie.Filter{UserID: u.ID, TagIDs: []int64{y.ID}, Status: movie.StatusWatched}
	if n, err := e.movies.Count(e.ctx, watched); err != nil || n != 1 {
		t.Fatalf("tag AND status: %d %v", n, err)
	}
	tv := movie.Filter{UserID: u.ID, TagIDs: []int64{y.ID}, MediaType: movie.MediaTV}
	if items, err := e.movies.List(e.ctx, tv); err != nil || len(items) != 1 || items[0].ID != series.ID {
		t.Fatalf("tag AND media type: %+v %v", items, err)
	}
	// Чужой тег ничего не находит.
	if n, err := e.movies.Count(e.ctx, movie.Filter{UserID: u.ID, TagIDs: []int64{foreignTag.ID}}); err != nil || n != 0 {
		t.Fatalf("foreign tag filter: %d %v", n, err)
	}
}

func TestLockUserMovieSerializesTagReplacement(t *testing.T) {
	e := newTagEnv(t)
	u, other := seedUser(t, 9831), seedUser(t, 9832)
	entry := e.entry(u.ID, 1, movie.MediaMovie, movie.StatusWatched)
	a := e.create(u.ID, "А", false)
	b := e.create(u.ID, "Б", false)
	m := newManager(t)

	if err := e.movies.LockUserMovie(e.ctx, other.ID, entry.ID); !errors.Is(err, movie.ErrNotFound) {
		t.Fatalf("foreign lock: %v", err)
	}

	// Первая транзакция блокирует запись и заменяет набор на [A], не коммитя.
	ctx1, err := m.BeginTransaction(e.ctx)
	if err != nil {
		t.Fatal(err)
	}
	var err1 error
	// При падении теста первую транзакцию нужно откатить, иначе соединение
	// останется занятым и тест повиснет вместо понятной ошибки.
	finished1 := false
	t.Cleanup(func() {
		if !finished1 {
			rollback := errors.New("test failed")
			m.FinishTransaction(ctx1, &rollback)
		}
	})
	if err1 = e.movies.LockUserMovie(ctx1, u.ID, entry.ID); err1 != nil {
		t.Fatal(err1)
	}
	if err1 = e.tags.ReplaceForUserMovie(ctx1, entry.ID, []int64{a.ID}); err1 != nil {
		t.Fatal(err1)
	}

	// Пока первая открыта, блокировка во второй ждёт до таймаута.
	func() {
		tctx, cancel := context.WithTimeout(e.ctx, 300*time.Millisecond)
		defer cancel()
		ctx2, err := m.BeginTransaction(tctx)
		if err != nil {
			t.Fatal(err)
		}
		lockErr := e.movies.LockUserMovie(ctx2, u.ID, entry.ID)
		rollback := errors.New("rollback")
		m.FinishTransaction(ctx2, &rollback)
		if lockErr == nil {
			t.Fatal("вторая блокировка не должна пройти, пока первая транзакция открыта")
		}
	}()

	// Третья транзакция заменяет набор на [B]; она обязана дождаться коммита первой.
	var committed atomic.Bool
	done := make(chan error, 1)
	go func() {
		ctx3, err := m.BeginTransaction(e.ctx)
		if err != nil {
			done <- err
			return
		}
		err = e.movies.LockUserMovie(ctx3, u.ID, entry.ID)
		if err == nil && !committed.Load() {
			err = errors.New("блокировка получена до коммита первой транзакции")
		}
		if err == nil {
			err = e.tags.ReplaceForUserMovie(ctx3, entry.ID, []int64{b.ID})
		}
		m.FinishTransaction(ctx3, &err)
		done <- err
	}()

	time.Sleep(200 * time.Millisecond) // даём третьей транзакции встать в ожидание
	committed.Store(true)
	finished1 = true
	m.FinishTransaction(ctx1, &err1)
	if err1 != nil {
		t.Fatal(err1)
	}
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("третья транзакция зависла")
	}

	card, err := e.movies.Get(e.ctx, u.ID, entry.ID)
	if err != nil || !equalIDs(tagIDs(card.Tags), []int64{b.ID}) {
		t.Fatalf("итоговый набор должен быть ровно последним: %+v %v", card.Tags, err)
	}
}

func TestReplaceForUserMovieDeletedTagIsUnknown(t *testing.T) {
	e := newTagEnv(t)
	u := seedUser(t, 9841)
	entry := e.entry(u.ID, 1, movie.MediaMovie, movie.StatusWatched)
	gone := e.create(u.ID, "Удалённый", false)
	if err := e.tags.Delete(e.ctx, u.ID, gone.ID); err != nil {
		t.Fatal(err)
	}
	if err := e.tags.ReplaceForUserMovie(e.ctx, entry.ID, []int64{gone.ID}); !errors.Is(err, tag.ErrUnknownTag) {
		t.Fatalf("err = %v", err)
	}
}
