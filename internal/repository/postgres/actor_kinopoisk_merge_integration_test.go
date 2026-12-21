//go:build integration

package postgres_test

import (
	"context"
	"testing"

	"github.com/arrowwhi/kinolist/internal/domain/movie"
	"github.com/arrowwhi/kinolist/internal/repository/postgres"
)

// Фильм Кинопоиска, добавленный раньше, завёл актёра только с kinopoisk_id.
// Когда состав того же человека приходит с обоими id, актёр заводится по
// TMDB id, а прежняя строка сливается в него вместе со связями и подписками.
func TestCastWithBothIDsMergesKinopoiskOnlyActor(t *testing.T) {
	truncate(t)
	ctx := context.Background()
	tx := newManager(t)
	movies := postgres.NewMovieRepository(tx)
	actors := postgres.NewActorRepository(tx)
	u := seedUser(t, 9911)

	tmdbFilm, err := movies.Upsert(ctx, movie.Movie{
		TMDBID: 9, Title: "Ночной беглец", MediaType: movie.MediaMovie, CastLoaded: true,
		Cast: []movie.CastMember{{TMDBID: 131, Name: "Джейк Джилленхол", OriginalName: "Джейк Джилленхол", ProfilePath: "/j.jpg"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	tmdbActor := tmdbFilm.Cast[0].ID

	oldKP, err := movies.Upsert(ctx, movie.Movie{
		KinopoiskID: 1, Title: "Старый фильм КП", MediaType: movie.MediaMovie, CastLoaded: true,
		Cast: []movie.CastMember{{KinopoiskID: 22692, Name: "Джейк Джилленхол", OriginalName: "Jake Gyllenhaal", Character: "Роль"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	kpActor := oldKP.Cast[0].ID
	if kpActor == tmdbActor {
		t.Fatal("setup: expected a duplicate")
	}
	if err := actors.Follow(ctx, u.ID, kpActor); err != nil {
		t.Fatal(err)
	}

	newKP, err := movies.Upsert(ctx, movie.Movie{
		KinopoiskID: 1207170, Title: "Скорая", MediaType: movie.MediaMovie, CastLoaded: true,
		Cast: []movie.CastMember{
			{TMDBID: 131, KinopoiskID: 22692, Name: "Джейк Джилленхол", OriginalName: "Jake Gyllenhaal", Character: "Дэнни"},
			{KinopoiskID: 5, Name: "Только Кинопоиск", OriginalName: "Only Kinopoisk"},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(newKP.Cast) != 2 || newKP.Cast[0].ID != tmdbActor || newKP.Cast[1].TMDBID != 0 || newKP.Cast[1].KinopoiskID != 5 {
		t.Fatalf("cast must reuse the TMDB actor: %+v", newKP.Cast)
	}

	var rows, kpOnly int
	var name, original, source string
	var kpID *int32
	if err := testPool.QueryRow(ctx, `SELECT count(*), count(*) FILTER (WHERE tmdb_id IS NULL) FROM actors`).Scan(&rows, &kpOnly); err != nil {
		t.Fatal(err)
	}
	if rows != 2 || kpOnly != 1 {
		t.Fatalf("duplicate must be merged: rows=%d kp-only=%d", rows, kpOnly)
	}
	if err := testPool.QueryRow(ctx, `SELECT name, original_name, name_source, kinopoisk_id FROM actors WHERE id=$1`, tmdbActor).
		Scan(&name, &original, &source, &kpID); err != nil {
		t.Fatal(err)
	}
	if name != "Джейк Джилленхол" || original != "Jake Gyllenhaal" || source != string(movie.NameSourceKinopoisk) || kpID == nil || *kpID != 22692 {
		t.Fatalf("merged actor: %q %q %q %v", name, original, source, kpID)
	}
	var linked int64
	var character string
	if err := testPool.QueryRow(ctx, `SELECT actor_id, character FROM movie_actors WHERE movie_id=$1`, oldKP.ID).Scan(&linked, &character); err != nil ||
		linked != tmdbActor || character != "Роль" {
		t.Fatalf("old film must point to the merged actor: %d %q %v", linked, character, err)
	}
	var follows int
	if err := testPool.QueryRow(ctx, `SELECT count(*) FROM user_actors WHERE user_id=$1 AND actor_id=$2`, u.ID, tmdbActor).Scan(&follows); err != nil || follows != 1 {
		t.Fatalf("follow must move to the merged actor: %d %v", follows, err)
	}
}
