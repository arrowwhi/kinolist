package tmdb

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/arrowwhi/kinolist/internal/config"
	"github.com/arrowwhi/kinolist/internal/domain/movie"
)

func TestCastByIMDbFindsTitleAndReturnsFullCast(t *testing.T) {
	cast := `{"cast":[{"id":131,"name":"Джейк Джилленхол","original_name":"Jake Gyllenhaal","character":"Danny","order":0}`
	for i := 0; i < 14; i++ {
		cast += fmt.Sprintf(`,{"id":%d,"name":"Extra %d","order":%d}`, 100+i, i, i+1)
	}
	cast += `],"crew":[]}`
	var paths []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		paths = append(paths, r.URL.Path)
		switch r.URL.Path {
		case "/find/tt4998632":
			if r.URL.Query().Get("external_source") != "imdb_id" {
				t.Errorf("external_source: %q", r.URL.RawQuery)
			}
			_, _ = fmt.Fprint(w, `{"movie_results":[{"id":763285}],"tv_results":[]}`)
		case "/movie/763285/credits":
			_, _ = fmt.Fprint(w, cast)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	client := New(config.TMDB{BaseURL: server.URL, APIKey: "test", Timeout: time.Second}, nil)

	got, err := client.CastByIMDb(context.Background(), "tt4998632", movie.MediaMovie)
	if err != nil || len(got) != 15 || got[0].TMDBID != 131 || got[0].OriginalName != "Jake Gyllenhaal" || got[0].Character != "Danny" {
		t.Fatalf("cast: %+v %v", got, err)
	}
	if _, err := client.CastByIMDb(context.Background(), "tt4998632", movie.MediaTV); !errors.Is(err, movie.ErrNotFound) {
		t.Fatalf("tv by movie imdb id: %v", err)
	}
	if _, err := client.CastByIMDb(context.Background(), "", movie.MediaMovie); !errors.Is(err, movie.ErrNotFound) {
		t.Fatalf("empty imdb id: %v", err)
	}
	if len(paths) != 3 {
		t.Fatalf("requests: %v", paths)
	}
}
