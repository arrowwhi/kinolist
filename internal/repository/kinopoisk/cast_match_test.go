package kinopoisk

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/arrowwhi/kinolist/internal/config"
	"github.com/arrowwhi/kinolist/internal/domain/movie"
)

type fakeCastResolver struct {
	cast   []movie.CastMember
	err    error
	imdbID string
	mt     movie.MediaType
}

func (f *fakeCastResolver) CastByIMDb(_ context.Context, imdbID string, mt movie.MediaType) ([]movie.CastMember, error) {
	f.imdbID, f.mt = imdbID, mt
	return f.cast, f.err
}

func TestDetailsMatchesCastWithTMDB(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v1/staff" {
			_, _ = fmt.Fprint(w, `[{"staffId":22692,"nameRu":"Джейк Джилленхол","nameEn":"Jake Gyllenhaal","description":"Дэнни","professionKey":"ACTOR"},
 {"staffId":5,"nameRu":"Только Кинопоиск","nameEn":"Only Kinopoisk","professionKey":"ACTOR"}]`)
			return
		}
		_, _ = fmt.Fprint(w, `{"kinopoiskId":1207170,"nameRu":"Скорая","imdbId":"tt4998632","type":"FILM"}`)
	}))
	defer server.Close()

	resolver := &fakeCastResolver{cast: []movie.CastMember{{TMDBID: 131, Name: "Джейк Джилленхол", OriginalName: "Jake Gyllenhaal", ProfilePath: "/j.jpg"}}}
	client := New(config.Kinopoisk{BaseURL: server.URL, APIKey: "test", Timeout: time.Second}).WithCastResolver(resolver)
	got, err := client.Details(context.Background(), 1207170, movie.MediaMovie)
	if err != nil || len(got.Cast) != 2 || resolver.imdbID != "tt4998632" || resolver.mt != movie.MediaMovie {
		t.Fatalf("details: %+v %v %+v", got.Cast, err, resolver)
	}
	if got.Cast[0].TMDBID != 131 || got.Cast[0].KinopoiskID != 22692 || got.Cast[0].Character != "Дэнни" {
		t.Fatalf("matched: %+v", got.Cast[0])
	}
	if got.Cast[1].TMDBID != 0 || got.Cast[1].KinopoiskID != 5 {
		t.Fatalf("kinopoisk-only actor: %+v", got.Cast[1])
	}

	// TMDB недоступен — состав остаётся составом Кинопоиска.
	resolver.err = movie.ErrProviderUnavailable
	got, err = client.Details(context.Background(), 1207170, movie.MediaMovie)
	if err != nil || len(got.Cast) != 2 || got.Cast[0].TMDBID != 0 {
		t.Fatalf("tmdb failure: %+v %v", got.Cast, err)
	}
}
